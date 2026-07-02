package pathfinder

import (
	"fmt"
	"pathfinder/models"
)

func PekkoFind(startName string, endName string, g models.Graph, trains models.Capacity) ([]models.Path, error) {
	start, end := g.StationMap[startName], g.StationMap[endName]

	fmt.Println(g.DistanceFromStart)

 	d, source, sink := InitializeDinic(g, start, end, models.Capacity(trains))

  	if len(g.Connections) > 5000000 {
   	return nil, nil
   }

  	maxFlow := d.MaxFlow(source, sink)
   	fmt.Println(maxFlow)

    paths, maxPathLength, pathLengths, err := d.extractPaths(source,sink,maxFlow)
    if err != nil {
    return nil, err
    }

    fmt.Println(paths)
    fmt.Println(pathLengths)

    minPathLength := g.DistanceFromStart[end]
    maxHorizon := calcHorizon(maxFlow, trains, uint32(maxPathLength))
    minHorizon := calcHorizon(maxFlow, trains, minPathLength)

    fmt.Println(minHorizon,maxHorizon)
	return nil, nil
}
