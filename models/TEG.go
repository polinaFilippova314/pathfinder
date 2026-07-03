package models

type TEGConfig struct {
	Start   StationID
	End     StationID
	Horizon Time
	Trains  uint32
}

type TEGBuilder struct {
	Domain        Graph
	Config        TEGConfig
	NodesPerLayer FlowNodeID
	Source        FlowNodeID
	Sink          FlowNodeID
}
