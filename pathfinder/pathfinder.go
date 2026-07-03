package pathfinder

import (
	"fmt"
	"math"
	"pathfinder/models"
)

func PekkoFind(startName string, endName string, g models.Graph, trains models.Capacity) ([]models.Path, error) {
	start, end := g.StationMap[startName], g.StationMap[endName]

	d, source, sink := InitializeDinic(g, start, end, models.Capacity(trains))
	if len(g.Connections) > 5000000 {
		return nil, nil
	}

	maxFlow := d.MaxFlow(source, sink)

	paths, maxPathLength, pathLengths, err := d.extractPaths(source, sink, maxFlow)
	if err != nil {
		return nil, err
	}

	fmt.Println("Maximum number of paths is", maxFlow)
	for i, v := range paths {
		fmt.Printf("Path %v length: %v\n", i, pathLengths[i])
		fmt.Println(v)
	}

	minPathLength := g.DistanceFromStart[end]
	maxHorizon := models.Time(calcHorizon(maxFlow, trains, uint32(maxPathLength)))
	minHorizon := models.Time(calcHorizon(maxFlow, trains, minPathLength))
	fmt.Println("Minimum Horizon", minHorizon)
	fmt.Println("Maximum Horizon", maxHorizon)
	sanity := float64(maxHorizon) * math.Sqrt(float64(len(g.Stations)*len(g.GraphEdges)))
	fmt.Println("Sanity check count: ", sanity)
	if sanity < 500000 {
		fmt.Println(TEG(g, start, end, trains, minHorizon, maxHorizon))
	} else {
		//TODO run the MCMF and run the scheduler to check our results, pick the best and return that. Also todo, fixing the path reconstructing from TEG.
	}

	return nil, nil
}
