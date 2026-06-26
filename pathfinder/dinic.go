package pathfinder

import (
	"math"
	"pathfinder/models"
)

type Dinic struct {
	Level []int
	Work []int
	Queue []uint32
	Graph [][]models.FlowEdge
}


func DinicMaxFlow(start uint16, end uint16, g models.Graph) int {

}

func NewDinic(count int) *Dinic {
	return &Dinic{
			Graph: make([][]models.FlowEdge, count),
			Level: make([]int, count),
			Work:  make([]int, count),
		}
}


func (d *Dinic) AddEdge(from, to uint32, cap uint16, info models.EdgeInfo) {
	if cap <= 0 {
		return
	}

	forward := models.FlowEdge{
		To:          to,
		From:         uint32(len(d.Graph[to])),
		Cap:         cap,
		OriginalCap: cap,
		Info:        info,
	}

	reverse := models.FlowEdge{
		To:          from,
		From:         uint32(len(d.Graph[from])),
		Cap:         0,
		OriginalCap: 0,
	}

	d.Graph[from] = append(d.Graph[from], forward)
	d.Graph[to] = append(d.Graph[to], reverse)
}
