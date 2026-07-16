package pathfinder

import (
	"fmt"
	"math"
	"pathfinder/models"
	"time"
)

type Dinic struct {
	Level     []int
	Work      []int
	Queue     []uint32
	Graph     [][]models.FlowEdge
	Source    models.FlowNodeID
	Sink      models.FlowNodeID
	LayerSize models.FlowNodeID
	Max       int
}

func NewDinic(count int) *Dinic {
	return &Dinic{
		Graph: make([][]models.FlowEdge, count),
		Level: make([]int, count),
		Work:  make([]int, count),
	}
}

func (d *Dinic) AddEdge(from, to models.FlowNodeID, cost models.Cost, infoID models.FlowInfoID, capacity models.Capacity, t models.EdgeType) {
	if capacity <= 0 {
		return
	}

	forward := models.FlowEdge{
		To:           to,
		ReverseIndex: models.FlowEdgeIndex(len(d.Graph[to])),
		Capacity:     capacity,
		Cost:         cost,
		OriginalCap:  capacity,
		Type:         t,
		InfoID:       infoID,
	}

	reverse := models.FlowEdge{
		To:           from,
		ReverseIndex: models.FlowEdgeIndex(len(d.Graph[from])),
		Capacity:     0,
		Cost:         -cost,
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
			if edge.Capacity == 0 {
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

		if edge.Capacity == 0 || d.Level[edge.To] != d.Level[current]+1 {
			d.Work[current]++
			continue
		}

		nextPush := pushed
		if edge.Capacity < nextPush {
			nextPush = edge.Capacity
		}

		sent := d.pushFlow(edge.To, end, nextPush)
		if sent == 0 {
			d.Work[current]++
			continue
		}

		edge.Capacity -= sent
		d.Graph[edge.To][edge.ReverseIndex].Capacity += sent
		return sent
	}

	return 0
}

func (d *Dinic) MaxFlow(source, sink models.FlowNodeID) models.TrainCount {

	total := 0

	for d.buildLevels(source, sink) {
		for i := range d.Work {
			d.Work[i] = 0
		}

		for {
			pushed := d.pushFlow(source, sink, models.InfiniteCapacity)
			if pushed == 0 {
				break
			}

			total += int(pushed)
		}
	}
	d.Max = total
	return models.TrainCount(total)
}

func BuildDinicNetwork(g models.Graph, start models.StationID, end models.StationID, trains models.TrainCount) *Dinic {
	source := models.FlowNodeID(len(g.Stations) * 2)
	sink := source + 1
	d := NewDinic(len(g.Stations)*2 + 2)
	d.Source = source
	d.Sink = sink

	d.AddEdge(source, inNode(start), 0, 0, models.InfiniteCapacity, models.TypeStart)
	d.AddEdge(outNode(end), sink, 0, 0, models.InfiniteCapacity, models.TypeEnd)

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

	for edgeID, edge := range g.Edges {
		infoID := models.FlowInfoID(edgeID)

		d.AddEdge(
			outNode(edge.From),
			inNode(edge.To),
			models.Cost(edge.Cost),
			infoID,
			edge.Capacity,
			models.TypeMove,
		)

		d.AddEdge(
			outNode(edge.To),
			inNode(edge.From),
			models.Cost(edge.Cost),
			infoID,
			edge.Capacity,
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

func FindDinicPaths(g models.Graph, start, end string, trains models.TrainCount) (time.Duration, []models.Path, error) {
	if start == end {
		return 0, nil, fmt.Errorf("Error: Start and End stations cannot be the same. [%v]", start)
	}
	startTime := time.Now()
	startID, endID := g.StationMap[start], g.StationMap[end]
	d := BuildDinicNetwork(g, startID, endID, models.TrainCount(trains))
	maxFlow := d.MaxFlow(d.Source, d.Sink)
	paths, err := extractUsedPaths(d.Graph, d.Source, d.Sink, maxFlow, 0, models.ExtractRegular)
	if err != nil {
		return 0, nil, err
	}
	return time.Since(startTime), paths, nil
}
func BFS(start models.StationID, end models.StationID, g models.Graph) ([]uint32, error) {
	distances := make([]uint32, len(g.Stations))
	for i := range distances {
		distances[i] = math.MaxUint32
	}

	distances[start] = 0

	buffer := []models.StationID{start}

	for head := 0; head < len(buffer); head++ {
		current := buffer[head]

		for _, edgeID := range g.Adjacency[current] {
			edge := g.Edges[edgeID]
			next, err := findNext(edge, current)
			if err != nil {
				return nil, err
			}

			if distances[next] != math.MaxUint32 {
				continue
			}
			distances[next] = distances[current] + 1
			if next == end {
				continue
			}
			buffer = append(buffer, models.StationID(next))
		}
	}
	return distances, nil
}

func findNext(edge models.GraphEdge, station models.StationID) (models.StationID, error) {
	if edge.From == station {
		return edge.To, nil
	}
	if edge.To == station {
		return edge.From, nil
	}
	return edge.To, fmt.Errorf("Error: Something went terribly wrong with finding next edge in BFS")
}
