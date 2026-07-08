package pathfinder

import (
	"fmt"
	"math"
	"pathfinder/models"
)

type Dinic struct {
	Level []int
	Work  []int
	Queue []uint32
	Graph [][]models.FlowEdge
	Source models.FlowNodeID
	Sink models.FlowNodeID
	LayerSize models.FlowNodeID
	Max int
}

func NewDinic(count int) *Dinic {
	return &Dinic{
		Graph: make([][]models.FlowEdge, count),
		Level: make([]int, count),
		Work:  make([]int, count),
	}
}

func (d *Dinic) AddEdge(from, to models.FlowNodeID, cost models.Cost, infoID models.FlowInfoID, cap models.Capacity, t models.EdgeType) {
	if cap <= 0 {
		return
	}

	forward := models.FlowEdge{
		To:     to,
		Rev:    models.FlowEdgeIndex(len(d.Graph[to])),
		Cap:    cap,
		Cost:   cost,
		OCap:   cap,
		Type: t,
		InfoID: infoID,
	}

	reverse := models.FlowEdge{
		To:   from,
		Rev:  models.FlowEdgeIndex(len(d.Graph[from])),
		Cap:  0,
		Cost: -cost,
	}

	d.Graph[from] = append(d.Graph[from], forward)
	d.Graph[to] = append(d.Graph[to], reverse)
}

func (d *Dinic) buildLevels(start, end models.FlowNodeID) bool {

	for i := range d.Level {
		d.Level[i] = -1
	}

	d.Level[start] = 0
	d.Queue = d.Queue[:0]
	d.Queue = append(d.Queue, uint32(start))

	for head := 0; head < len(d.Queue); head++ {
		current := models.FlowNodeID(d.Queue[head])
		for _, edge := range d.Graph[current] {
			if edge.Cap == 0 {
				continue
			}
			if d.Level[edge.To] != -1 {
				continue
			}

			d.Level[edge.To] = d.Level[current] + 1
			d.Queue = append(d.Queue, uint32(edge.To))
		}
	}

	return d.Level[end] != -1
}

func (d *Dinic) pushFlow(current, end models.FlowNodeID, pushed models.Capacity) models.Capacity {
	if pushed == 0 {
		return 0
	}

	if current == end {
		return pushed
	}

	for d.Work[current] < len(d.Graph[current]) {
		edgeIndex := d.Work[current]
		edge := &d.Graph[current][edgeIndex]

		if edge.Cap == 0 || d.Level[edge.To] != d.Level[current]+1 {
			d.Work[current]++
			continue
		}

		nextPush := pushed
		if edge.Cap < nextPush {
			nextPush = edge.Cap
		}

		sent := d.pushFlow(edge.To, end, nextPush)
		if sent == 0 {
			d.Work[current]++
			continue
		}

		edge.Cap -= sent
		d.Graph[edge.To][edge.Rev].Cap += sent
		return sent
	}

	return 0
}

func (d *Dinic) extractPaths(source, sink models.FlowNodeID, maxFlow int) ([]models.Path, int, []int, error) {
	paths := make([]models.Path, 0, maxFlow)
	var longest int
	lengths := []int{}

	for i := 0; i < maxFlow; i++ {
		path := models.Path{}
		current := source
		length := 0

		for current != sink {
			found := false
			for edgeIndex := range d.Graph[current] {
				edge := &d.Graph[current][edgeIndex]

				if edge.OCap == 0 || edge.OCap <= edge.Cap {
					continue
				}
				edge.Cap++
				if models.Cost(edge.Cost) > 0 {
					nextStation := models.StationID(edge.To / 2)
					path = append(path, nextStation)
				}
				length += int(models.Cost(edge.Cost))
				current = edge.To
				found = true
				break
			}
			if !found {
				return nil, 0, nil, fmt.Errorf("Error: Something wrong extracting paths from Dinic's.")
			}
		}
		lengths = append(lengths, length)
		if length > longest {
			longest = length
		}
		paths = append(paths, path)
	}

	return paths, longest, lengths, nil
}

func (d *Dinic) MaxFlow(source, sink models.FlowNodeID) int {

	total := 0
	inf := models.Capacity(math.MaxUint32)

	for d.buildLevels(source, sink) {
		for i := range d.Work {
			d.Work[i] = 0
		}

		for {
			pushed := d.pushFlow(source, sink, inf)
			if pushed == 0 {
				break
			}

			total += int(pushed)
		}
	}
	d.Max = total
	return total
}

func InitializeDinic(g models.Graph, start models.StationID, end models.StationID, trains models.Capacity) *Dinic {
	source := models.FlowNodeID(len(g.Stations) * 2)
	sink := source + 1
	d := NewDinic(len(g.Stations)*2 + 2)
	d.Source = source
	d.Sink = sink

	d.AddEdge(source, inNode(start), 0, 0, trains, models.TypeStart)
	d.AddEdge(outNode(end), sink, 0, 0, trains, models.TypeEnd)

	for stationID, station := range g.Stations {
		d.AddEdge(
			inNode(models.StationID(stationID)),
			outNode(models.StationID(stationID)),
			0,
			0,
			station.Capacity,
			models.TypeInternal,
		)
	}

	for edgeID, edge := range g.GraphEdges {
		infoID := models.FlowInfoID(edgeID)

		d.AddEdge(
			outNode(edge.From),
			inNode(edge.To),
			models.Cost(edge.Cost),
			infoID,
			edge.Cap,
			models.TypeMove,
		)
		d.AddEdge(
			outNode(edge.To),
			inNode(edge.From),
			models.Cost(edge.Cost),
			infoID,
			edge.Cap,
			models.TypeMove,
		)
	}
	return d
}

func inNode(id models.StationID) models.FlowNodeID {
	return models.FlowNodeID(id) * 2
}

func outNode(id models.StationID) models.FlowNodeID {
	return models.FlowNodeID(id)*2 + 1
}
