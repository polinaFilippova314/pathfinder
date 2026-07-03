package pathfinder

import (
	"pathfinder/models"
)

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
