package pathfinder

import (
	"fmt"
	"pathfinder/models"
)

func Find(start string, end string, graph models.Graph) ([]models.Path, error) {
	result, err := findAllPath(start, end, graph)
	if err != nil {
		return nil, fmt.Errorf("Error: no path between %s and %s", start, end)
	}
	return result, nil
}
func findAllPath(start string, end string, graph models.Graph) ([]models.Path, error) {
	usedEdges := make(map[[2]uint16]bool)
	result := []models.Path{}
	visitedLocal := make([]bool, len(graph.Stations))
	cameFrom := make([]uint16, len(graph.Stations))

	var err error
	for {
		tempResult := models.Path{}
		tempResult, err = BFS(start, end, graph, usedEdges, visitedLocal, cameFrom)
		if err != nil {
			break
		}

		result = append(result, tempResult)
		for i := 0; i < len(tempResult)-1; i++ {
			usedEdges[[2]uint16{tempResult[i], tempResult[i+1]}] = true
		}
	}
	if len(result) == 0 {
		return nil, err
	}
	return result, nil
}
