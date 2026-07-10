package pathfinder

import (
	"fmt"
	"pathfinder/models"
	"pathfinder/scheduler"
	"time"
)

func Find(start string, end string, graph models.Graph) ([]models.Path, error) {
	_, result, err := FindAllPath(start, end, graph)
	if err != nil {
		return nil, err
	}
	return result, nil
}
func FindAllPath(start string, end string, graph models.Graph) (time.Duration, []models.Path, error) {
	startTime := time.Now()
	usedEdges := make(map[[2]models.StationID]bool)
	result := []models.Path{}
	visitedLocal := make([]bool, len(graph.Stations))
	cameFrom := make([]models.StationID, len(graph.Stations))

	var err error
	for {
		tempResult := models.Path{}
		tempResult, err = defaultBFS(start, end, graph, usedEdges, visitedLocal, cameFrom)
		if err != nil {
			break
		}

		result = append(result, tempResult)
		for i := 0; i < len(tempResult)-1; i++ {
			usedEdges[[2]models.StationID{tempResult[i], tempResult[i+1]}] = true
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
	longest, lengths := parsePaths(paths)
	minTime := scheduler.MinimumFinishTime(lengths, int(trains))
	if err != nil {
		return nil, err
	}
	fmt.Println("Min turns to complete:", minTime)
	for _, v := range paths {
		fmt.Println(v)
	}

	fmt.Println("Path Lengths", lengths)
	fmt.Println("Longest path:", longest)
	fmt.Println("MCMF took: ", MCMFTime)

	fmt.Println("\nUsing time-expanded graph!")
	TEGTime, TEGTurns, paths, err := SolveTimeExpandedGraph(g, start, end, trains)
	if err != nil {
		return nil, err
	}
	fmt.Println("Min turns to complete:", TEGTurns)
	for _, v := range paths {
		fmt.Println(v)
	}
	longest, lengths = parsePaths(paths)
	fmt.Println("Path Lengths", lengths)
	fmt.Println("Longest path:", longest)
	fmt.Println("TEG took: ", TEGTime)

	return paths, nil
}
