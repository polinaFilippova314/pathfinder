package pathfinder

import (
	"fmt"
	"pathfinder/models"
	"time"
)

func buildTimeExpandedGraph(g models.Graph, start, end models.StationID, horizon models.Time, trains models.TrainCount) *Dinic {
	maxLayers := horizon + 1
	layerSize := models.FlowNodeID(len(g.Stations) * 2)

	source := models.FlowNodeID(int(maxLayers) * int(layerSize))
	sink := source + 1
	d := NewDinic(int(sink + 1))
	d.Source = source
	d.Sink = sink
	d.LayerSize = layerSize

	d.AddEdge(source, inTimeExpandedNode(start, 0, layerSize), 0, 0, models.Capacity(trains), models.TypeStart)

	for time := models.Time(0); time <= horizon; time++ {

		d.AddEdge(outTimeExpandedNode(end, time, layerSize), sink, 0, 0, models.Capacity(trains), models.TypeEnd)

		for stationID, station := range g.Stations {
			d.AddEdge(
				inTimeExpandedNode(models.StationID(stationID), time, layerSize),
				outTimeExpandedNode(models.StationID(stationID), time, layerSize),
				0,
				0,
				station.Capacity,
				models.TypeInternal,
			)
			if time < horizon {
				d.AddEdge(
					outTimeExpandedNode(models.StationID(stationID), time, layerSize),
					inTimeExpandedNode(models.StationID(stationID), time+1, layerSize),
					0,
					0,
					station.Capacity,
					models.TypeWait,
				)
			}
		}

		for edgeID, edge := range g.Edges {
			infoID := models.FlowInfoID(edgeID)
			arrivalTime := time + edge.Cost
			if arrivalTime > horizon {
				continue
			}
			d.AddEdge(
				outTimeExpandedNode(edge.From, time, layerSize),
				inTimeExpandedNode(edge.To, arrivalTime, layerSize),
				models.Cost(edge.Cost),
				infoID,
				edge.Capacity,
				models.TypeMove,
			)
			d.AddEdge(
				outTimeExpandedNode(edge.To, time, layerSize),
				inTimeExpandedNode(edge.From, arrivalTime, layerSize),
				models.Cost(edge.Cost),
				infoID,
				edge.Capacity,
				models.TypeMove,
			)
		}
	}
	return d
}

func inTimeExpandedNode(id models.StationID, time models.Time, layerSize models.FlowNodeID) models.FlowNodeID {
	return models.FlowNodeID(id)*2 + models.FlowNodeID(time)*models.FlowNodeID(layerSize)
}

func outTimeExpandedNode(id models.StationID, time models.Time, layerSize models.FlowNodeID) models.FlowNodeID {
	return inTimeExpandedNode(id, time, layerSize) + 1
}

func canFinishWithinHorizon(g models.Graph, start, end models.StationID, trains models.TrainCount, horizon models.Time) (bool, *Dinic) {
	d := buildTimeExpandedGraph(g, start, end, horizon, trains)
	result := d.MaxFlow(d.Source, d.Sink)
	return result >= trains, d
}

func SolveTimeExpandedGraph(g models.Graph, start, end string, trains models.TrainCount) (time.Duration, models.Time, []models.Path, error) {
	if start == end {
		return 0, 0, nil, fmt.Errorf("Error: Start and End stations cannot be the same. [%v]", start)
	}

	if trains > 65535 {
		return 0, 0, nil, fmt.Errorf("Error: Too many trains, TEG maxes out at 65535. [%v]", trains)
	}

	startTime := time.Now()

	startID, endID := g.StationMap[start], g.StationMap[end]

	d := BuildDinicNetwork(g, startID, endID, models.TrainCount(trains))

	maxFlow := d.MaxFlow(d.Source, d.Sink)

	if maxFlow == 0 {
		return 0, 0, nil, fmt.Errorf("No flow found between start and end.")
	}

	paths, err := extractUsedPaths(d.Graph, d.Source, d.Sink, maxFlow, 0, models.ExtractRegular)
	if err != nil {
		return 0, 0, nil, err
	}

	longest, _ := parsePaths(paths)
	minPathLength := g.DistanceFromStart[endID]
	max := models.Time(calculateHorizon(maxFlow, trains, longest))
	min := models.Time(calculateHorizon(maxFlow, trains, int(minPathLength)))

	costPerTurn := 1500 + 6*len(g.Stations) + 4*len(g.Edges)
	totalCost := int(max) * costPerTurn

	if totalCost > 5_000_000 {
		return 0, 0, nil, fmt.Errorf("Too expensive, TEG will take forever!")
	}

	var best *Dinic
	var middle models.Time

	for min < max {
		middle = min + (max-min)/2
		bigger, _ := canFinishWithinHorizon(g, startID, endID, trains, middle)
		if bigger {
			max = middle
		} else {
			min = middle + 1
		}
	}

	ok, best := canFinishWithinHorizon(g, startID, endID, trains, min)
	if !ok {
		return 0, 0, nil, fmt.Errorf("Error: Something wrong with the final finish check in TEG")
	}

	paths, err = extractUsedPaths(best.Graph, best.Source, best.Sink, trains, best.LayerSize, models.ExtractTEG)
	if err != nil {
		return 0, 0, nil, err
	}
	return time.Since(startTime), min, paths, nil
}
