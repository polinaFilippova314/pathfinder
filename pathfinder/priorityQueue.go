package pathfinder

import (
	"container/heap"
	"pathfinder/models"
)

type QueuePath struct {
	ID       models.StationID
	To       []models.StationID
	Distance float64
	Index    int
}

type PriorityQueue []*QueuePath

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
	path := x.(*QueuePath)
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

func (pq *PriorityQueue) update(path *QueuePath, to []models.StationID, distance float64) {
	path.To = to
	path.Distance = distance
	heap.Fix(pq, path.Index)
}
