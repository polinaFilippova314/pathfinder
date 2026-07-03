package graph

import (
	"math"
	"pathfinder/models"
)

func parseEdges(c [][]models.StationID, s []models.Station) ([]models.GraphEdge, [][]models.GraphEdgeID, error) {

	totalEdges := 0
	degree := make([]int, len(s))

	for from, destinations := range c {
		totalEdges += len(destinations)
		degree[from] += len(destinations)

		for _, to := range destinations {
			degree[to]++
		}
	}

	edges := make([]models.GraphEdge, 0, totalEdges)
	adj := make([][]models.GraphEdgeID, len(s))

	for i := range adj {
		adj[i] = make([]models.GraphEdgeID, 0, degree[i])
	}

	for i, start := range c {
		for _, end := range start {
			newEdge := models.GraphEdge{
				From: models.StationID(i),
				To:   end,
				Cap:  1,
				Cost: 1,
				//Cost: models.Cost(calcDistance(s[models.StationID(i)].X, s[models.StationID(i)].Y,s[end].X, s[end].Y)),
			}
			edges = append(edges, newEdge)
			edgeID := models.GraphEdgeID(len(edges) - 1)
			adj[models.StationID(i)] = append(adj[models.StationID(i)], edgeID)
			adj[end] = append(adj[end], edgeID)
		}
	}

	return edges, adj, nil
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
