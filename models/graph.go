package models

type Graph struct {
	Stations          []Station
	Edges             []GraphEdge
	Adjacency         [][]GraphEdgeID
	StationMap        map[string]StationID
	ShortestPath      uint32
}
