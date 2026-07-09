package graph

import (
	"fmt"
	"strings"
)

func parseConnections(rawData []byte, stations map[string]uint16) ([][]uint16, map[uint16][]uint16, error) {
	connections := [][]uint16{}
	connMap := make(map[uint16][]uint16)
	for _, conn := range strings.Split(string(rawData), "\n") {
		start, end, ok := strings.Cut(conn, "-")
		if !ok {
			return nil, nil, fmt.Errorf("Error: Could not parse connection - %v", conn)
		}
		start, end = strings.TrimSpace(start), strings.TrimSpace(end)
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

		for _, c := range connections[startID] {
			if c == endID {
				return nil, nil, fmt.Errorf("Error: Duplicate connection found between [%v - %v] ", start, end)
			}
		}

		connections[startID] = append(connections[startID], endID)
		connMap[startID] = append(connMap[startID], endID)
	}
	return connections, connMap, nil
}
