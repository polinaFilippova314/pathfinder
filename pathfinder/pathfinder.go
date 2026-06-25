package pathfinder

import (
	"fmt"
	"pathfinder/models"
)

type Dinic struct {
	Level []int
	Work []int
	Queue []models.FlowNodeID
	Graph [][]models.FlowEdge
}

func PekkoFind(start string, end string, trains int, g models.Graph) ([]models.Path, error) {
	si, exists := g.StationMap[start]
	if !exists {
		return nil, fmt.Errorf("Error: Start station does not exist - %s",start)
	}
	ei, exists := g.StationMap[end]
	if !exists {
		return nil, fmt.Errorf("Error: End station does not exist - %s",end)
	}

	visited := make(map[uint16]struct{})

	fmt.Println(si,ei,visited)


	if g.Stations[g.StationMap[start]].DistanceToEnd == 0 {
		return nil, fmt.Errorf("Error: No path from between %s and %s", start, end)
	}
	return nil, nil
}

func pekkoDijkstra(start string, end string, g *models.Graph) (*models.Graph, error) {

	return g, nil
}

func pekkoDinic() {

}

func NewDinic(count int) *Dinic {
	return &Dinic{
			Graph: make([][]models.Edge, count),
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
