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
	Rev    FlowEdgeIndex
	To     FlowNodeID
	Cap    Capacity
	Cost   Cost
	OCap   Capacity
	InfoID FlowInfoID
}

type EdgeInfo struct {
	Type EdgeType
	From GraphEdgeID
	To   GraphEdgeID
	Time Time
}

type GraphEdge struct {
	From StationID
	To   StationID
	Cost Cost
	Cap  Capacity
}
