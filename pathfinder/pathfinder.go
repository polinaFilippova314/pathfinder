package pathfinder

import (
	"fmt"
	"pathfinder/models"
)

func PekkoFind(startName string, endName string, g models.Graph, trains models.Capacity) ([]models.Path, error) {
	start, end := g.StationMap[startName], g.StationMap[endName]

	fmt.Println(BFS(start, end, g))

 	d, source, sink := InitializeDinic(g, start, end, models.Capacity(trains))
  	maxFlow := d.MaxFlow(source, sink)
   	fmt.Println(maxFlow)

	return nil, nil
}
