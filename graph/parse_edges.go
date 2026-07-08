package graph

import (
	"math"
	"pathfinder/models"
)

func parseEdges(connections [][]models.StationID, stations []models.Station) ([]models.GraphEdge, [][]models.GraphEdgeID, error) {
	totalEdges := 0
	degree := make([]int, len(stations))

	for from, destinations := range connections {
		totalEdges += len(destinations)
		degree[from] += len(destinations)

		for _, to := range destinations {
			degree[to]++
		}
	}

	edges := make([]models.GraphEdge, 0, totalEdges)
	adjacency := make([][]models.GraphEdgeID, len(stations))

	for i := range adjacency {
		adjacency[i] = make([]models.GraphEdgeID, 0, degree[i])
	}

	for i, destinations := range connections {
		for _, end := range destinations {
			newEdge := models.GraphEdge{
				From:     models.StationID(i),
				To:       end,
				Capacity: 1,
				Cost:     1,
				//Cost: models.Cost(calcDistance(stations[models.StationID(i)].X, stations[models.StationID(i)].Y, stations[end].X, stations[end].Y)),
			}
			edges = append(edges, newEdge)
			edgeID := models.GraphEdgeID(len(edges) - 1)
			adjacency[models.StationID(i)] = append(adjacency[models.StationID(i)], edgeID)
			adjacency[end] = append(adjacency[end], edgeID)
		}
	}

	return edges, adjacency, nil
}

func calcDistance(x1, y1, x2, y2 uint32) float64 {
	x := float64(int32(x1) - int32(x2))
	if x < 0 {
		x *= -1
	}

	y := float64(int32(y1) - int32(y2))
	if y < 0 {
		y *= -1
	}
	return math.Sqrt((x*x + y*y))
}
