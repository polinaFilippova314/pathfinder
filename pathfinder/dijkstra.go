// Used for shortest-path searches inside min-cost max-flow.

package pathfinder

import (
	"container/heap"
	"pathfinder/models"
)

func (m *MinCostMaxFlow) Dijkstra(start, end models.FlowNodeID) bool {
	pq := make(PriorityQueue, 0)
	heap.Init(&pq)
	inf := models.InfiniteCost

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

type QueueNode struct {
	ID       models.FlowNodeID
	Distance models.Cost
	Index    int
}

type PriorityQueue []*QueueNode

func (pq PriorityQueue) Len() int { return len(pq) }

func (pq PriorityQueue) Less(i, j int) bool {
	return pq[i].Distance < pq[j].Distance
}

func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].Index = i
	pq[j].Index = j
}

func (pq *PriorityQueue) Push(x any) {
	n := len(*pq)
	path := x.(*QueueNode)
	path.Index = n
	*pq = append(*pq, path)
}

func (pq *PriorityQueue) Pop() any {
	old := *pq
	n := len(old)
	path := old[n-1]
	old[n-1] = nil
	path.Index = -1
	*pq = old[0 : n-1]
	return path
}
