package graph

import (
	"fmt"
	"pathfinder/models"
	"strings"
)

func ParseConnections(rawData []byte, stations map[string]models.StationID) ([][]models.GraphEdgeID, []models.GraphEdge, error) {
	adjacency := make([][]models.GraphEdgeID, len(stations))
	edges := make([]models.GraphEdge, 0)
	seen := make(map[[2]models.StationID]struct{})

	if len(rawData) == 0 {
		return nil, nil, fmt.Errorf("Error: No valid connections in input")
	}

	for _, conn := range strings.Split(string(rawData), "\n") {
		if conn == "" {
			continue
		}
		start, end, ok := strings.Cut(conn, "-")
		if !ok {
			return nil, nil, fmt.Errorf("Error: Could not parse connection - %v", conn)
		}

		start, end = strings.TrimSpace(start), strings.TrimSpace(end)
		if start == end {
			return nil, nil, fmt.Errorf("Error: Start and end stations are the same - %v", start)
		}

		if start > end {
			start, end = end, start
		}

		startID, exists := stations[start]
		if !exists {
			return nil, nil, fmt.Errorf("Error: Connection start not found - %v", start)
		}

		endID, exists := stations[end]
		if !exists {
			return nil, nil, fmt.Errorf("Error: Connection end not found - %v", end)
		}

		if _, exists := seen[[2]models.StationID{startID, endID}]; exists {
			return nil, nil, fmt.Errorf("Error: Duplicate connection found between [%v - %v] ", start, end)
		}

		seen[[2]models.StationID{startID, endID}] = struct{}{}

		edgeID := models.GraphEdgeID(len(edges))
		edges = append(edges, models.GraphEdge{From: startID, To: endID})
		adjacency[startID] = append(adjacency[startID], edgeID)
		adjacency[endID] = append(adjacency[endID], edgeID)

	}
	return adjacency, edges, nil
}
