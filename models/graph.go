package models

type Graph struct {
	Stations          []Station
	GraphEdges        []GraphEdge
	Connections       [][]StationID
	CoordList         []Coordinate
	Adjacent          [][]GraphEdgeID
	StationMap        map[string]StationID
	ConnectionMap     map[StationID][]StationID
	CoordinateMap     map[Coordinate]StationID
	DistanceFromStart []uint32
	DistanceToEnd     []uint32
}

type FlowGraph struct {
	Adj     [][]FlowEdge
	TypeIDs []EdgeInfo
}
