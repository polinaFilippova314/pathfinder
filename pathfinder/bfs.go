package pathfinder

import (
	"fmt"
	"pathfinder/models"
)

func BFS(start string, end string, graph models.Graph, visited map[uint16]bool) (models.Path, error) {
	path := models.Path{}
	cameFrom := make(map[uint16]uint16)
	startID := graph.StationMap[start]
	endID := graph.StationMap[end]
	visitedLocal := make(map[uint16]bool)
	for k, v := range visited {
		visitedLocal[k] = v
	}

	queue := []uint16{startID}
	visitedLocal[startID] = true
	//search for path
	breakFlag := false
	for len(queue) != 0 {
		current := queue[0]
		queue = queue[1:]
		for _, v := range graph.ConnectionMap[current] {
			if visitedLocal[v] {
				continue
			}
			visitedLocal[v] = true
			cameFrom[v] = current
			queue = append(queue, v)
			if v == endID {
				breakFlag = true
				break
			}
		}
		if breakFlag {
			break
		}
	}
	//return the path
	current := endID
	if _, exists := cameFrom[endID]; !exists {
		return nil, fmt.Errorf("Error: no path between %s and %s", start, end)
	}
	for current != startID {
		path = append(path, current)

		if current != endID {
			visited[current] = true
		}
		current = cameFrom[current]
	}
	path = append(path, startID)
	//reverse
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}

	return path, nil
}
