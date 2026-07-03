package pathfinder

import (
	"pathfinder/models"
)

type MinCostMaxFlow struct {
     Graph [][]models.FlowEdge
     Distance  []models.Cost // or signed int type
     PrevStation []models.FlowNodeID
     PrevEdge []models.FlowEdgeIndex
     Potential   []models.Cost
 }

 func newMCMF(count int) *MinCostMaxFlow {
 	return &MinCostMaxFlow{
  	Graph: make([][]models.FlowEdge, count),
    Distance: make([]models.Cost, count),
    PrevStation: make([]models.FlowNodeID, count),
    PrevEdge: make([]models.FlowEdgeIndex, count),
    Potential: make([]models.Cost, count),
  }
 }

func (m *MinCostMaxFlow) AddEdge(from, to models.FlowNodeID, cost models.Cost, infoID models.FlowInfoID, cap models.Capacity) {
	if cap <= 0 {
		return
	}

	forward := models.FlowEdge{
		To:     to,
		Rev:    models.FlowEdgeIndex(len(m.Graph[to])),
		Cap:    cap,
		Cost:   cost,
		OCap:   cap,
		InfoID: infoID,
	}

	reverse := models.FlowEdge{
		To:   from,
		Rev:  models.FlowEdgeIndex(len(m.Graph[from])),
		Cap:  0,
		Cost: -cost,
	}

	m.Graph[from] = append(m.Graph[from], forward)
	m.Graph[to] = append(m.Graph[to], reverse)
}

func initMCMF(g models.Graph, start models.StationID, end models.StationID, trains models.Capacity) (*MinCostMaxFlow, models.FlowNodeID, models.FlowNodeID) {
	source := models.FlowNodeID(len(g.Stations)*2)
	sink := source + 1
	m := newMCMF(len(g.Stations)*2+2)

	m.AddEdge(source, inNode(start),0,0,trains)
	m.AddEdge(outNode(end), sink, 0,0,trains)

	for stationID, station := range g.Stations {
		m.AddEdge(
			inNode(models.StationID(stationID)),
			outNode(models.StationID(stationID)),
			0,
			0,
			station.Capacity,
		)
	}

	for edgeID, edge := range g.GraphEdges {
		infoID := models.FlowInfoID(edgeID)

		m.AddEdge(
			outNode(edge.From),
			inNode(edge.To),
			models.Cost(edge.Cost),
			infoID,
			edge.Cap,
		)
  		m.AddEdge(
              outNode(edge.To),
              inNode(edge.From),
              models.Cost(edge.Cost),
              infoID,
              edge.Cap,
          )
	}
	return m, source, sink
}
