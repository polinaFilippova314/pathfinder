package graph

import "pathfinder/models"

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
			}
			edges = append(edges, newEdge)
			edgeID := models.GraphEdgeID(len(edges) - 1)
			adjacency[models.StationID(i)] = append(adjacency[models.StationID(i)], edgeID)
			adjacency[end] = append(adjacency[end], edgeID)
		}
	}

	return edges, adjacency, nil
}
