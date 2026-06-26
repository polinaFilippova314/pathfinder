package pathfinder

import (
	"fmt"
	"math"
	"pathfinder/models"
)

func PekkoFind(start string, end string, g models.Graph) ([]models.Path, error) {
	if err := checkStationsExist(start, end, g); err != nil {
		return nil, err
	}

	g.DistanceFromStart = BFS(start, end, g)
	g.DistanceToEnd = BFS(end, start, g)

	if err := checkPathExists(start, end, g); err != nil {
		return nil, err
	}
	PruneStations(&g)

	return nil, nil
}

func checkStationsExist(start string, end string, g models.Graph) error {
	_, exists := g.StationMap[start]
	if !exists {
		return fmt.Errorf("Error: Start station does not exist - %s", start)
	}
	_, exists = g.StationMap[end]
	if !exists {
		return fmt.Errorf("Error: End station does not exist - %s", end)
	}
	return nil
}

func checkPathExists(start string, end string, g models.Graph) error {
	endID := g.StationMap[end]
	if g.DistanceFromStart[endID] == math.MaxUint32 {
		return fmt.Errorf("Error: No path between start and end stations [%v][%v]", start, end)
	}
	return nil
}

func PruneStations(g *models.Graph) {
	prunedStations := []models.Station{}
	prunedDTE := []uint32{}
	prunedDFS := []uint32{}

	for i, v := range g.Stations {
		if g.DistanceToEnd[i] == math.MaxUint32 || g.DistanceFromStart[i] == math.MaxUint32 {continue}
		prunedStations = append(prunedStations, v)
		prunedDTE = append(prunedDTE, g.DistanceToEnd[i])
		prunedDFS = append(prunedDFS, g.DistanceFromStart[i])
	}
	g.Stations = prunedStations
	g.DistanceFromStart = prunedDFS
	g.DistanceToEnd = prunedDTE
}
