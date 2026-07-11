package pathfinder

import (
	"fmt"
	"pathfinder/models"
)

func defaultBFS(start string, end string, graph models.Graph, usedEdges map[[2]models.StationID]bool, visitedLocal []bool, cameFrom []models.StationID, bfsEdgeMap map[models.StationID][]models.StationID) (models.Path, error) {
	path := models.Path{}
	var startID models.StationID
	var endID models.StationID
	var ok bool
	found := false
	if startID, ok = graph.StationMap[start]; !ok {
		return nil, fmt.Errorf("Error: there is no %s station", start)
	}
	if endID, ok = graph.StationMap[end]; !ok {
		return nil, fmt.Errorf("Error: there is no %s station", end)
	}
	queue := []models.StationID{startID}
	clear(visitedLocal)
	clear(cameFrom)
	visitedLocal[startID] = true

	//search for path
outer:
	for len(queue) != 0 {
		current := queue[0]
		queue = queue[1:]
		for _, v := range bfsEdgeMap[current] {
			if visitedLocal[v] || usedEdges[[2]models.StationID{current, v}] {
				continue
			}
			visitedLocal[v] = true
			cameFrom[v] = current
			queue = append(queue, v)
			if v == endID {
				found = true
				break outer
			}
		}
	}
	//return the path
	current := endID
	if !found {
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

func BuildBFSEdges(g models.Graph) map[models.StationID][]models.StationID {
	bfsEdgeMap := make(map[models.StationID][]models.StationID)
	for k, edges := range g.ConnectionMap {
		bfsEdgeMap[k] = append(bfsEdgeMap[k], edges...)
		for _, edge := range edges {
			bfsEdgeMap[edge] = append(bfsEdgeMap[edge], k)
		}
	}

	return bfsEdgeMap
}
