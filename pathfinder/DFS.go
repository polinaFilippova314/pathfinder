package pathfinder

import (
	"math"
	"pathfinder/models"
)

func DFS(start models.StationID, end models.StationID, g models.Graph) []uint32 {
	distances := make([]uint32, len(g.Stations))
	for i := range distances {
		distances[i] = math.MaxUint32
	}

	distances[start] = 0

	var rec func(cd uint32, current models.StationID, adj []models.StationID, end models.StationID)
	rec = func(cd uint32, current models.StationID, adj []models.StationID, end models.StationID) {
		for _, v := range adj {
			if v == end {
				continue
			}
			if distances[v] != math.MaxUint32 {
				continue
			}
			distances[v] = distances[current] + 1
			rec(distances[v], v, g.Connections[v], end)
		}
	}

	for _, v := range g.Connections[start] {
		if distances[v] != math.MaxUint32 {
			continue
		}
		if v == end {
			continue
		}
		distances[v] = distances[start] + 1
		rec(distances[v], v, g.Connections[v], end)
	}

	return distances
}
