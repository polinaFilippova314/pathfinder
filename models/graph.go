package models

type Graph struct {
	Stations      []Station
	Connections   [][]uint16
	Adjacent [][]GraphEdge
	StationMap map[string]uint16
	ConnectionMap map[uint16][]uint16
	CoordinateMap map[Coordinate]uint16
}
