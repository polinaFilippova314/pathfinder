package graph

import (
	"fmt"
	"math"
	"pathfinder/models"
)

func pruneStations(g models.Graph, distanceFromStart, distanceToEnd []uint32) (models.Graph, error) {
	oldToNew := make(map[models.StationID]models.StationID)
	prunedStations := make([]models.Station, 0, len(g.Stations))

	for index, station := range g.Stations {
		oldID := models.StationID(index)
		if distanceFromStart[oldID] == math.MaxUint32 || distanceToEnd[oldID] == math.MaxUint32 {
			continue
		}
		newID := models.StationID(len(prunedStations))
		oldToNew[oldID] = newID
		prunedStations = append(prunedStations, station)
	}

	numPruned := len(g.Stations) - len(prunedStations)
	if numPruned != 0 {
		fmt.Println("PruneStations Removed ", numPruned, "irrelevant stations.")
	}

	newStationMap, err := buildStationMap(prunedStations)
	if err != nil {
		return g, err
	}

	newEdges := make([]models.GraphEdge, 0, len(g.Edges))
	newAdjacency := make([][]models.GraphEdgeID, len(prunedStations))

	for _, edge := range g.Edges {
		newFrom, fromExists := oldToNew[edge.From]
		newTo, toExists := oldToNew[edge.To]

		if !fromExists || !toExists {
			continue
		}
		edgeID := models.GraphEdgeID(len(newEdges))
		newEdges = append(newEdges, models.GraphEdge{From: newFrom, To: newTo})
		newAdjacency[newFrom] = append(newAdjacency[newFrom], edgeID)
		newAdjacency[newTo] = append(newAdjacency[newTo], edgeID)
	}

	g.Stations = prunedStations
	g.StationMap = newStationMap
	g.Adjacency = newAdjacency
	g.Edges = newEdges

	return g, nil
}
