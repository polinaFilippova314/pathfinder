package pathfinder

import (
	"fmt"
	"pathfinder/models"
	"pathfinder/scheduler"
)

func PekkoFind(startName string, endName string, g models.Graph, trains models.Capacity) ([]models.Path, error) {
	start, end := g.StationMap[startName], g.StationMap[endName]

	d := InitializeDinic(g, start, end, models.Capacity(trains))

	maxFlow := d.MaxFlow(d.Source, d.Sink)

	if maxFlow == 0 {
		return nil, fmt.Errorf("No flow found between start and end.")
	}

	_, maxPathLength, _, err := d.extractPaths(d.Source, d.Sink, maxFlow)
	if err != nil {
		return nil, err
	}

	fmt.Println("Maximum number of paths is", maxFlow)

	minPathLength := g.DistanceFromStart[end]
	maxHorizon := models.Time(calcHorizon(maxFlow, trains, uint32(maxPathLength)))
	minHorizon := models.Time(calcHorizon(maxFlow, trains, minPathLength))

	fmt.Println("Minimum Horizon", minHorizon)
	fmt.Println("Maximum Horizon", maxHorizon)

	costPerTurn := 1500 + 6*len(g.Stations) + 4*len(g.GraphEdges)
	totalCost := int(maxHorizon) * costPerTurn

	fmt.Println("Sanity check count: ", totalCost)

	paths, longest, lengths, err := MCMF(g, start, end, trains, models.Capacity(maxFlow))
	minTime := scheduler.TimeToFinish(lengths,int(trains))
	if err != nil {return nil, err}
	fmt.Println("Min turns to complete:",minTime)
	for _, v := range paths {
		fmt.Println(v)
	}
	fmt.Println("Path Lengths",lengths)
	fmt.Println("Longest path:", longest)

	 /* if totalCost < 5_000_000 {
		minTime, paths, longest, lengths, err := TEG(g, start, end, trains, minHorizon, maxHorizon)
		if err != nil {return nil, err}
		fmt.Println("Min turns to complete:",minTime)
		for _, v := range paths {
			fmt.Println(v)
		}
		fmt.Println("Path Lengths",lengths)
		fmt.Println("Longest path:", longest)
		// format properly for output

	} else {
	//	MCMF(g, start, end, models.Capacity(maxFlow))
	} */

	return nil, nil
}
