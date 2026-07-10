package pathfinder

import (
	"fmt"
	"math"
	"pathfinder/models"
	"pathfinder/scheduler"
	"time"
)

type MinCostMaxFlow struct {
	Graph       [][]models.FlowEdge
	Distance    []models.Cost // or signed int type
	PrevStation []models.FlowNodeID
	PrevEdge    []models.FlowEdgeIndex
	Potential   []models.Cost
	Source      models.FlowNodeID
	Sink        models.FlowNodeID
}

func newMinCostMaxFlow(count int) *MinCostMaxFlow {
	return &MinCostMaxFlow{
		Graph:       make([][]models.FlowEdge, count),
		Distance:    make([]models.Cost, count),
		PrevStation: make([]models.FlowNodeID, count),
		PrevEdge:    make([]models.FlowEdgeIndex, count),
		Potential:   make([]models.Cost, count),
	}
}

func (m *MinCostMaxFlow) AddEdge(from, to models.FlowNodeID, cost models.Cost, infoID models.FlowInfoID, capacity models.Capacity, t models.EdgeType) {
	if capacity <= 0 {
		return
	}

	forward := models.FlowEdge{
		To:           to,
		ReverseIndex: models.FlowEdgeIndex(len(m.Graph[to])),
		Capacity:     capacity,
		Cost:         cost,
		OriginalCap:  capacity,
		InfoID:       infoID,
		Type:         t,
	}

	reverse := models.FlowEdge{
		To:           from,
		ReverseIndex: models.FlowEdgeIndex(len(m.Graph[from])),
		Capacity:     0,
		Cost:         -cost,
	}

	m.Graph[from] = append(m.Graph[from], forward)
	m.Graph[to] = append(m.Graph[to], reverse)
}

func initMinCostMaxFlow(g models.Graph, start models.StationID, end models.StationID, trains models.Capacity) *MinCostMaxFlow {
	source := models.FlowNodeID(len(g.Stations) * 2)
	sink := source + 1
	m := newMinCostMaxFlow(len(g.Stations)*2 + 2)
	m.Source = source
	m.Sink = sink
	m.AddEdge(source, inNode(start), 0, 0, trains, models.TypeStart)
	m.AddEdge(outNode(end), sink, 0, 0, trains, models.TypeEnd)

	for stationID, station := range g.Stations {
		m.AddEdge(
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

		m.AddEdge(
			outNode(edge.From),
			inNode(edge.To),
			models.Cost(edge.Cost),
			infoID,
			edge.Capacity,
			models.TypeMove,
		)
		m.AddEdge(
			outNode(edge.To),
			inNode(edge.From),
			models.Cost(edge.Cost),
			infoID,
			edge.Capacity,
			models.TypeMove,
		)
	}
	return m
}

func (m *MinCostMaxFlow) RunFlow(pc models.TrainCount) models.TrainCount {
	flow := models.Capacity(0)
	pathCount := models.Capacity(pc)
	for flow < pathCount && m.Dijkstra(m.Source, m.Sink) {
		pushed := pathCount - flow

		for v := m.Sink; v != m.Source; v = m.PrevStation[v] {
			prev := m.PrevStation[v]
			edgeIndex := m.PrevEdge[v]
			edge := &m.Graph[prev][edgeIndex]

			if edge.Capacity < pushed {
				pushed = edge.Capacity
			}
		}
		if pushed == 0 {
			break
		}
		for v := m.Sink; v != m.Source; v = m.PrevStation[v] {
			prev := m.PrevStation[v]
			edgeIndex := m.PrevEdge[v]
			edge := &m.Graph[prev][edgeIndex]
			edge.Capacity -= pushed
			m.Graph[edge.To][edge.ReverseIndex].Capacity += pushed
		}
		flow += pushed
	}
	return models.TrainCount(flow)
}

func FindMinCostMaxFlowPaths(g models.Graph, start, end string, trains models.TrainCount) (time.Duration, []models.Path, error) {
	if start == end {
		return 0, nil, fmt.Errorf("Error: Start and End stations cannot be the same. [%v]", start)
	}

	startTime := time.Now()

	startID, endID := g.StationMap[start], g.StationMap[end]

	d := BuildDinicNetwork(g, startID, endID, models.TrainCount(trains))

	maxFlow := d.MaxFlow(d.Source, d.Sink)

	if maxFlow == 0 {
		return 0, nil, fmt.Errorf("No flow found between start and end.")
	}

	var paths []models.Path
	minTime := int(math.MaxUint32)

	for i := models.TrainCount(1); i <= maxFlow; i++ {
		m := initMinCostMaxFlow(g, startID, endID, models.Capacity(i))
		flow := int(m.RunFlow(i))
		if flow < int(models.Capacity(i)) {
			break
		}

		newPaths, err := extractUsedPaths(m.Graph, m.Source, m.Sink, i, 0, models.ExtractRegular)
		if err != nil {
			return 0, nil, err
		}
		newLengths, _ := scheduler.CalcWeightedLengths(newPaths, g)
		finish := scheduler.MinimumFinishTime(newLengths, int(trains))
		if finish < minTime {
			minTime = finish
			paths = newPaths
		}
	}
	return time.Since(startTime), paths, nil
}
