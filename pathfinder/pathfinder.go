package pathfinder

import (
	"fmt"
	"math"
	"pathfinder/models"
)

func PekkoFind(startString string, endString string, g models.Graph) ([]models.Path, error) {
	start, end, err := checkStationsExist(startString, endString, g)
	if err != nil {
		return nil, err
	}

	g.DistanceFromStart, err = BFS(start, end, g)
	if err != nil {
		return nil, err
	}

	g.DistanceToEnd, err = BFS(end, start, g)
	if err != nil {
		return nil, err
	}

	if err := checkPathExists(start, end, g); err != nil {
		return nil, err
	}
	PruneStations(&g)

	return nil, nil
}

func checkStationsExist(startString string, endString string, g models.Graph) (models.StationID, models.StationID, error) {
	start, exists := g.StationMap[startString]
	if !exists {
		return 0, 0, fmt.Errorf("Error: Start station does not exist - %v", start)
	}
	end, exists := g.StationMap[endString]
	if !exists {
		return 0, 0, fmt.Errorf("Error: End station does not exist - %v", end)
	}
	return start, end, nil
}

func checkPathExists(start models.StationID, end models.StationID, g models.Graph) error {
	if g.DistanceFromStart[end] == math.MaxUint32 {
		return fmt.Errorf("Error: No path between start and end stations [%v][%v]", start, end)
	}
	return nil
}

func PruneStations(g *models.Graph) {
	prunedStations := []models.Station{}
	prunedDTE := []uint32{}
	prunedDFS := []uint32{}

	for i, v := range g.Stations {
		if g.DistanceToEnd[i] == math.MaxUint32 || g.DistanceFromStart[i] == math.MaxUint32 {
			continue
		}
		prunedStations = append(prunedStations, v)
		prunedDTE = append(prunedDTE, g.DistanceToEnd[i])
		prunedDFS = append(prunedDFS, g.DistanceFromStart[i])
	}

	fmt.Print("PruneStations: Removed", len(g.Stations)-len(prunedStations), "unreachable stations")

	g.Stations = prunedStations
	g.DistanceFromStart = prunedDFS
	g.DistanceToEnd = prunedDTE
}
