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
	visited := make(map[uint16]bool)
	result := []models.Path{}

	var err error
	for {
		tempResult := models.Path{}
		tempResult, err = BFS(start, end, graph, visited)
		if err != nil {
			break
		}

		result = append(result, tempResult)
		if len(tempResult) == 2 {
			break
		}
	}
	if len(result) == 0 {
		return nil, err
	}
	return result, nil
}
