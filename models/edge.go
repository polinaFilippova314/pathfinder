package models

type EdgeType uint8

const (
	TypeInternal EdgeType = iota
	TypeWait
	TypeMove
	TypeStart
	TypeEnd
)

type FlowEdge struct {
	ReverseIndex FlowEdgeIndex
	To           FlowNodeID
	Capacity     Capacity
	Cost         Cost
	OriginalCap  Capacity
	Type         EdgeType
}

type GraphEdge struct {
	From     StationID
	To       StationID
}
