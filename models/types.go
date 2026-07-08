package models

type StationID uint16
type GraphEdgeID uint32
type Time uint32
type Capacity uint32
type Cost int32

type FlowNodeID uint32
type FlowEdgeIndex uint32
type FlowInfoID uint32
type Path []StationID

type TrainSchedule []TrainStep
