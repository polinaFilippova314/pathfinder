// Used for min-cost max-flow distance weighted pathfinding

package pathfinder

import (
	"container/heap"
	"math"
	"pathfinder/models"
)

func (m *MinCostMaxFlow) Dijkstra(start, end models.FlowNodeID) bool {
	pq := make(PriorityQueue, 0)
	heap.Init(&pq)
	inf := models.Cost(math.MaxInt32)

	for i := range m.Distance {
		m.Distance[i] = inf
	}

	m.Distance[start] = 0

	heap.Push(&pq, &QueueNode{
		ID:       start,
		Distance: 0,
	})

	for pq.Len() != 0 {
		x := heap.Pop(&pq)
		current := x.(*QueueNode)

		if current.Distance != m.Distance[current.ID] {
			continue
		}

		for edgeIndex := range m.Graph[current.ID] {
			edge := &m.Graph[current.ID][edgeIndex]
			if edge.Capacity == 0 {
				continue
			}

			next := edge.To
			reducedCost := edge.Cost + m.Potential[current.ID] - m.Potential[next]
			nextDistance := current.Distance + reducedCost

			if nextDistance < m.Distance[next] {
				m.Distance[next] = nextDistance
				m.PrevStation[next] = current.ID
				m.PrevEdge[next] = models.FlowEdgeIndex(edgeIndex)

				newItem := &QueueNode{
					ID:       next,
					Distance: nextDistance,
				}
				heap.Push(&pq, newItem)
			}
		}
	}
	if m.Distance[end] == inf {
		return false
	}

	for i := range m.Potential {
		if m.Distance[i] != inf {
			m.Potential[i] += m.Distance[i]
		}
	}

	return true
}
