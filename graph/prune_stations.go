package graph

import (
	"fmt"
	"math"
	"pathfinder/models"
)

func pruneStations(g models.Graph) (models.Graph, error) {
	pruned, oldToNew, err := buildPrunedStations(g)
	if err != nil {
		return g, err
	}

	g.Stations = pruned.Stations
	g.DistanceFromStart = pruned.DistanceFromStart
	g.DistanceToEnd = pruned.DistanceToEnd

	newStationMap, err := buildStationMap(g.Stations)
	if err != nil {
		return g, err
	}
	g.StationMap = newStationMap

	newGraph, err := rebuildGraph(g, oldToNew)
	if err != nil {
		return g, err
	}

	return newGraph, nil
}

func buildPrunedStations(g models.Graph) (models.Graph, map[models.StationID]models.StationID, error) {
	oldToNew := make(map[models.StationID]models.StationID)

	prunedStations := []models.Station{}
	prunedDistanceFromStart := []uint32{}
	prunedDistanceToEnd := []uint32{}

	for index, station := range g.Stations {
		oldID := models.StationID(index)
		if !relevantNode(g, oldID) {
			continue
		}

		newID := models.StationID(len(prunedStations))
		oldToNew[oldID] = newID
		prunedStations = append(prunedStations, station)
		prunedDistanceFromStart = append(prunedDistanceFromStart, g.DistanceFromStart[oldID])
		prunedDistanceToEnd = append(prunedDistanceToEnd, g.DistanceToEnd[oldID])
	}

	numPruned := len(g.Stations) - len(prunedStations)
	if numPruned != 0 {
		fmt.Println("PruneStations: Removed", numPruned, "unreachable stations")
	}

	newGraph := models.Graph{
		Stations:          prunedStations,
		DistanceFromStart: prunedDistanceFromStart,
		DistanceToEnd:     prunedDistanceToEnd,
	}

	return newGraph, oldToNew, nil
}

func rebuildGraph(g models.Graph, oldToNew map[models.StationID]models.StationID) (models.Graph, error) {
	oldConnections := g.Connections
	newConnections := make([][]models.StationID, len(g.Stations))
	newConnectionMap := make(map[models.StationID][]models.StationID)

	for fromID, destinations := range oldConnections {
		newID, exists := oldToNew[models.StationID(fromID)]
		if !exists {
			continue
		}
		for _, toID := range destinations {
			newToID, exists := oldToNew[toID]
			if !exists {
				continue
			}
			newConnections[newID] = append(newConnections[newID], newToID)
			newConnectionMap[newID] = append(newConnectionMap[newID], newToID)
		}
	}

	g.Connections = newConnections
	g.ConnectionMap = newConnectionMap

	return g, nil
}

func relevantNode(g models.Graph, stationID models.StationID) bool {
	inf := uint32(math.MaxUint32)
	if g.DistanceFromStart[stationID] != inf && g.DistanceToEnd[stationID] != inf {
		return true
	}
	return false
}
