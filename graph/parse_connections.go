package graph

import (
	"fmt"
	"pathfinder/models"
	"strings"
)

func ParseConnections(rawData []byte, stations map[string]models.StationID) ([][]models.StationID, map[models.StationID][]models.StationID, error) {
	connections := make([][]models.StationID, len(stations))
	connMap := make(map[models.StationID][]models.StationID)
	edges := make(map[[2]models.StationID]struct{})

	if len(rawData) == 0 {
		return connections, connMap, fmt.Errorf("Error: No valid connections in input")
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

		// if start > end {
		// 	start, end = end, start
		// }

		startID, exists := stations[start]
		if !exists {
			return nil, nil, fmt.Errorf("Error: Connection start not found - %v", start)
		}

		endID, exists := stations[end]
		if !exists {
			return nil, nil, fmt.Errorf("Error: Connection end not found - %v", end)
		}

		if _, exists := edges[[2]models.StationID{startID, endID}]; exists {
			return nil, nil, fmt.Errorf("Error: Duplicate connection found between [%v - %v] ", start, end)
		}

		edges[[2]models.StationID{startID, endID}] = struct{}{}
		connections[startID] = append(connections[startID], endID)
		connMap[startID] = append(connMap[startID], endID)
		connections[endID] = append(connections[endID], startID)
		connMap[endID] = append(connMap[endID], startID)
	}
	return connections, connMap, nil
}
