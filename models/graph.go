package models

type Graph struct {
	Stations          []Station
	Edges             []GraphEdge
	Connections       [][]StationID
	Coordinates       []Coordinate
	Adjacency         [][]GraphEdgeID
	StationMap        map[string]StationID
	ConnectionMap     map[StationID][]StationID
	CoordinateMap     map[Coordinate]StationID
	DistanceFromStart []uint32
	DistanceToEnd     []uint32
}

type FlowGraph struct {
	Adjacency [][]FlowEdge
	EdgeInfo  []EdgeInfo
}
