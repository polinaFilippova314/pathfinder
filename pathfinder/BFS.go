// This is used inside the dinic for max flow calculations
package pathfinder

import (
	"math"

	"pathfinder/models"
)

func BFS(start string, end string, g models.Graph) []uint32 {
	distances := make([]uint32, len(g.Stations))
	for i := range distances {
		distances[i] = math.MaxUint32
	}

	startID := g.StationMap[start]
	endID := g.StationMap[end]
	distances[startID] = 0

	buffer := []uint16{startID}

	for len(buffer) != 0 {
		current := buffer[0]
		buffer = buffer[1:]

		for _, v := range g.Connections[current] {
			if distances[v] != math.MaxUint32 {
				continue
			}
			if v == endID {continue}

			distances[v] = distances[current] + 1
			buffer = append(buffer, v)
		}
	}
	return distances
}
