package models

type EdgeType int

const (
	TypeInternal EdgeType = iota
	TypeWait
	TypeMove
	TypeStart
	TypeEnd

)
type FlowEdge struct {
	From uint32
	To uint32
	Cap uint16
	OriginalCap uint16
	Info EdgeInfo
}

type EdgeInfo struct {
	Type EdgeType
	From uint16
	To uint16
	Time uint32
}

type GraphEdge struct {
	To         uint16
	Length uint32
	Cap   uint8
}
