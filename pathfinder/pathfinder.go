package pathfinder

import (
	"fmt"
	"pathfinder/models"
	"pathfinder/scheduler"
	"time"
)

func Find(start string, end string, graph models.Graph, trains int) ([]models.Path, error) {
	_, result, err := FindMinCostMaxFlowPaths(graph, start, end, models.TrainCount(trains))

	if err != nil {
		return nil, err
	}
	return result, nil
}
func FindAllPath(start string, end string, graph models.Graph, bfsEdgeMap map[models.StationID][]models.StationID) (time.Duration, []models.Path, error) {
	if start == end {
		return 0, nil, fmt.Errorf("Error: Start and End stations cannot be the same. [%v]", start)
	}

	startTime := time.Now()
	usedEdges := make(map[[2]models.StationID]bool)
	result := []models.Path{}
	visitedLocal := make([]bool, len(graph.Stations))
	cameFrom := make([]models.StationID, len(graph.Stations))

	var err error
	for {
		tempResult := models.Path{}
		tempResult, err = defaultBFS(start, end, graph, usedEdges, visitedLocal, cameFrom, bfsEdgeMap)
		if err != nil {
			break
		}

		result = append(result, tempResult)
		for i := 0; i < len(tempResult)-1; i++ {
			usedEdges[[2]models.StationID{tempResult[i], tempResult[i+1]}] = true
			usedEdges[[2]models.StationID{tempResult[i+1], tempResult[i]}] = true
		}
	}
	if len(result) == 0 {
		return 0, nil, err
	}
	return time.Since(startTime), result, nil
}

func FindPaths(start string, end string, g models.Graph, trains models.TrainCount) ([]models.Path, error) {

	fmt.Println("\nUsing min-cost max-flow!")
	MCMFTime, paths, err := FindMinCostMaxFlowPaths(g, start, end, trains)
	_, lengths := parsePaths(paths)
	minTime := scheduler.MinimumFinishTime(lengths, int(trains))
	if err != nil {
		return nil, err
	}
	fmt.Println("Min turns to complete:", minTime)

	fmt.Println("Path Lengths", lengths)
	fmt.Println("MCMF took: ", MCMFTime)

	return paths, nil
}
