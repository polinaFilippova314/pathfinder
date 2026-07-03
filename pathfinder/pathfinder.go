package pathfinder

import (
	"fmt"
	"pathfinder/models"
)

func PekkoFind(startName string, endName string, g models.Graph, trains models.Capacity) ([]models.Path, error) {
	start, end := g.StationMap[startName], g.StationMap[endName]

	d, source, sink := InitializeDinic(g, start, end, models.Capacity(trains))

	maxFlow := d.MaxFlow(source, sink)

	if maxFlow == 0 {
		return nil, fmt.Errorf("No flow found between start and end.")
	}

	_, maxPathLength, _, err := d.extractPaths(source, sink, maxFlow)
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

	if totalCost < 5_000_000 {
		fmt.Println(TEG(g, start, end, trains, minHorizon, maxHorizon))
	} else {
		//TODO run the MCMF and run the scheduler to check our results, pick the best and return that. Also todo, fixing the path reconstructing from TEG.
	}

	return nil, nil
}
