package pathfinder

import (
	"fmt"
	"math"
	"pathfinder/models"
)

// used to calculate distances from beginning station to end station, used for pruning unaccessable stations
func BFS(start models.StationID, end models.StationID, g models.Graph) ([]uint32, error) {
	distances := make([]uint32, len(g.Stations))
	for i := range distances {
		distances[i] = math.MaxUint32
	}

	distances[start] = 0

	buffer := []models.StationID{start}

	for head := 0; head < len(buffer); head++ {
		current := buffer[head]

		for _, edgeID := range g.Adjacency[current] {
			edge := g.Edges[edgeID]
			next, err := findNext(edge, current)
			if err != nil {
				return nil, err
			}

			if distances[next] != math.MaxUint32 {
				continue
			}
			distances[next] = distances[current] + 1
			if next == end {
				continue
			}
			buffer = append(buffer, models.StationID(next))
		}
	}
	return distances, nil
}

func findNext(edge models.GraphEdge, station models.StationID) (models.StationID, error) {
	if edge.From == station {
		return edge.To, nil
	}
	if edge.To == station {
		return edge.From, nil
	}
	return edge.To, fmt.Errorf("Error: Something went terribly wrong with finding next edge in BFS")
}
