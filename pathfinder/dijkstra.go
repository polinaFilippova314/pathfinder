// Preliminary pathfinder, used to eliminate impossible paths and to check there exists at least 1 path between start and end

package pathfinder

import (
	"container/heap"
	"math"
	"pathfinder/models"
)

func Dijkstra(start string, end string, g *models.Graph) []float64 {
	pq := make(PriorityQueue, 0)
	heap.Init(&pq)

	distances := make([]float64, len(g.Stations))
	for i := range distances {
		distances[i] = math.MaxUint32
	}

	startID := g.StationMap[start]
	endID := g.StationMap[end]
	distances[startID] = 0

	heap.Push(&pq, QueuePath{
		ID:       startID,
		To:       g.Connections[startID],
		Distance: 0.0})

	for pq.Len() != 0 {
		x := heap.Pop(&pq)
		current := x.(*QueuePath)
		if current.Distance != math.MaxUint32 {
			continue
		}
		if current.ID == endID {
			continue
		}

		for _, v := range current.To {

			nextDist := current.Distance + math.Sqrt(float64(g.Stations[v].X*g.Stations[v].X+g.Stations[v].Y*g.Stations[v].Y))
			distances[v] = nextDist
			next := QueuePath{
				ID:       v,
				To:       g.Connections[v],
				Distance: nextDist}
			heap.Push(&pq, next)
		}
	}

	return distances
}
