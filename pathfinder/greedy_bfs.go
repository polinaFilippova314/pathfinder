package pathfinder

import (
	"fmt"
	"pathfinder/models"
	"time"
)

func GreedyBFS(start string, end string, graph models.Graph, bfsEdgeMap map[models.StationID][]models.StationID) (time.Duration, []models.Path, error) {
	if start == end {
		return 0, nil, fmt.Errorf("Error: Start and End stations cannot be the same. [%v]", start)
	}

	startTime := time.Now()
	usedEdges := make(map[[2]models.StationID]bool)
	result := []models.Path{}
	visitedLocal := make([]bool, len(graph.Stations))
	cameFrom := make([]models.StationID, len(graph.Stations))

	var err error
	for {
		tempResult := models.Path{}
		tempResult, err = defaultBFS(start, end, graph, usedEdges, visitedLocal, cameFrom, bfsEdgeMap)
		if err != nil {
			break
		}

		result = append(result, tempResult)
		for i := 0; i < len(tempResult)-1; i++ {
			usedEdges[[2]models.StationID{tempResult[i], tempResult[i+1]}] = true
			usedEdges[[2]models.StationID{tempResult[i+1], tempResult[i]}] = true
		}
	}
	if len(result) == 0 {
		return 0, nil, err
	}
	return time.Since(startTime), result, nil
}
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
