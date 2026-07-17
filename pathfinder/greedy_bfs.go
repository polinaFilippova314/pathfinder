package pathfinder

import (
	"fmt"
	"pathfinder/models"
	"time"
)

// finds a set of as many possible simulateneous greedy paths as possible
func GreedyBFS(start string, end string, graph models.Graph) (time.Duration, []models.Path, error) {
	if start == end {
		return 0, nil, fmt.Errorf("Error: Start and End stations cannot be the same. [%v]", start)
	}

	startTime := time.Now()

	usedEdges := make([]bool, len(graph.Edges))
	result := []models.Path{}
	visitedLocal := make([]bool, len(graph.Stations))
	cameFrom := make([]models.StationID, len(graph.Stations))
	cameFromEdge := make([]models.GraphEdgeID, len(graph.Stations))

	var err error
	for {
		tempResult := models.Path{}
		tempResult, err = defaultBFS(start, end, graph, usedEdges, visitedLocal, cameFrom, cameFromEdge)
		if err != nil {
			break
		}

		result = append(result, tempResult)

	}
	if len(result) == 0 {
		return 0, nil, err
	}
	return time.Since(startTime), result, nil
}

// finds a single shortest path through the graph
func defaultBFS(start string, end string, graph models.Graph, usedEdges []bool, visitedLocal []bool, cameFrom []models.StationID, cameFromEdge []models.GraphEdgeID) (models.Path, error) {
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
	clear(cameFromEdge)
	visitedLocal[startID] = true

	//search for path
outer:
	for len(queue) != 0 {
		current := queue[0]
		queue = queue[1:]
		for _, v := range graph.Adjacency[current] {
			if usedEdges[v] {
				continue
			}

			var next models.StationID
			edge := graph.Edges[v]

			if current == edge.From {
				next = edge.To
			} else if current == edge.To {
				next = edge.From
			} else {
				return nil, fmt.Errorf("Error: adjacency edge %d is not connected to station %d", v, current)
			}

			if visitedLocal[next] {
				continue
			}

			visitedLocal[next] = true
			cameFrom[next] = current
			cameFromEdge[next] = v
			queue = append(queue, next)
			if next == endID {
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
		usedEdges[cameFromEdge[current]] = true
		current = cameFrom[current]
	}
	path = append(path, startID)

	//reverse
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}

	return path, nil
}
