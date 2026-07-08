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
	InfoID       FlowInfoID
}

type EdgeInfo struct {
	Type       EdgeType
	FromEdgeID GraphEdgeID
	ToEdgeID   GraphEdgeID
	Time       Time
}

type GraphEdge struct {
	From     StationID
	To       StationID
	Cost     Time
	Capacity Capacity
}
