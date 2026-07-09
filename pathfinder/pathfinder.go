package pathfinder

import (
	"fmt"
	"pathfinder/models"
	"pathfinder/scheduler"
)

func Find(start string, end string, graph models.Graph) ([]models.Path, error) {
	result, err := findAllPath(start, end, graph)
	if err != nil {
		return nil, err
	}
	return result, nil
}
func findAllPath(start string, end string, graph models.Graph) ([]models.Path, error) {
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
		return nil, err
	}
	return result, nil
}

func FindPaths(startName string, endName string, g models.Graph, trains models.TrainCount) ([]models.Path, error) {
	start, end := g.StationMap[startName], g.StationMap[endName]

	d := BuildDinicNetwork(g, start, end, models.TrainCount(trains))

	maxFlow := d.MaxFlow(d.Source, d.Sink)

	if maxFlow == 0 {
		return nil, fmt.Errorf("No flow found between start and end.")
	}

	_, _, maxPathLength, err := extractUsedPaths(d.Graph, d.Source, d.Sink, maxFlow, 0, models.ExtractRegular)
	if err != nil {
		return nil, err
	}

	fmt.Println("Maximum number of paths is", maxFlow)

	minPathLength := g.DistanceFromStart[end]
	maxHorizon := models.Time(calculateHorizon(maxFlow, trains, uint32(maxPathLength)))
	minHorizon := models.Time(calculateHorizon(maxFlow, trains, minPathLength))

	fmt.Println("Minimum Horizon", minHorizon)
	fmt.Println("Maximum Horizon", maxHorizon)

	costPerTurn := 1500 + 6*len(g.Stations) + 4*len(g.Edges)
	totalCost := int(maxHorizon) * costPerTurn

	fmt.Println("Sanity check count: ", totalCost)

	fmt.Println("\nUsing min-cost max-flow!")
	paths, longest, lengths, err := FindMinCostMaxFlowPaths(g, start, end, trains, models.Capacity(maxFlow))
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

	if totalCost < 5_000_000 {
		fmt.Println("\nUsing time-expanded graph!")
		minTime, paths, longest, lengths, err := SolveTimeExpandedGraph(g, start, end, trains, minHorizon, maxHorizon)
		if err != nil {
			return nil, err
		}
		fmt.Println("Min turns to complete:", minTime)
		for _, v := range paths {
			fmt.Println(v)
		}
		fmt.Println("Path Lengths", lengths)
		fmt.Println("Longest path:", longest)
	}

	return nil, nil
}
