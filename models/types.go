package models

import "math"

type StationID uint16
type GraphEdgeID uint32
type Time uint32
type Capacity uint16
type Cost int32
type TrainCount uint32

type FlowNodeID uint32
type FlowEdgeIndex uint32
type FlowInfoID uint32
type Path []StationID

const InfiniteCapacity Capacity = math.MaxUint16
const InfiniteCost Cost = math.MaxInt32
