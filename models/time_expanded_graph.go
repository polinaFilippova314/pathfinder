package models

type TimeExpandedConfig struct {
	Start   StationID
	End     StationID
	Horizon Time
	Trains  uint32
}

type TimeExpandedBuilder struct {
	Domain        Graph
	Config        TimeExpandedConfig
	NodesPerLayer FlowNodeID
	Source        FlowNodeID
	Sink          FlowNodeID
}
