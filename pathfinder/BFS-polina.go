package pathfinder

import (
	"fmt"
	"pathfinder/models"
)

func BFS(start string, end string, graph models.Graph, usedEdges map[[2]uint16]bool) (models.Path, error) {
	path := models.Path{}
	cameFrom := make([]uint16, len(graph.Stations))
	startID := graph.StationMap[start]
	endID := graph.StationMap[end]
	visitedLocal := make([]bool, len(graph.Stations))

	queue := []uint16{startID}
	visitedLocal[startID] = true
	//search for path
outer:
	for len(queue) != 0 {
		current := queue[0]
		queue = queue[1:]
		for _, v := range graph.ConnectionMap[current] {
			if visitedLocal[v] || usedEdges[[2]uint16{current, v}] {
				continue
			}
			visitedLocal[v] = true
			cameFrom[v] = current
			queue = append(queue, v)
			if v == endID {
				break outer
			}
		}
	}
	//return the path
	current := endID
	if cameFrom[endID] == 0 {
		return nil, fmt.Errorf("Error: no path between %s and %s", start, end)
	}
	for current != startID {
		path = append(path, current)
		current = cameFrom[current]
	}
	path = append(path, startID)
	//reverse
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}

	return path, nil
}
