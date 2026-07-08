package pathfinder

import (
	"fmt"
	"pathfinder/models"
	"time"
)

func buildTimeExpandedGraph(g models.Graph, start, end models.StationID, horizon models.Time) *Dinic {
	maxLayers := horizon + 1
	layerSize := models.FlowNodeID(len(g.Stations) * 2)

	source := models.FlowNodeID(int(maxLayers) * int(layerSize))
	sink := source + 1
	d := NewDinic(int(sink + 1))
	d.Source = source
	d.Sink = sink
	d.LayerSize = layerSize

	d.AddEdge(source, inTimeExpandedNode(start, 0, layerSize), 0, 0, models.InfiniteCapacity, models.TypeStart)

	for time := models.Time(0); time <= horizon; time++ {

		d.AddEdge(outTimeExpandedNode(end, time, layerSize), sink, 0, 0, models.InfiniteCapacity, models.TypeEnd)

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
	d := buildTimeExpandedGraph(g, start, end, horizon)
	result := d.MaxFlow(d.Source, d.Sink)
	return result >= int(trains), d
}

func SolveTimeExpandedGraph(g models.Graph, start, end models.StationID, trains models.TrainCount, min, max models.Time) (models.Time, []models.Path, int, []int, error) {

	startTime := time.Now()

	var best *Dinic
	var middle models.Time

	for min < max {
		middle = min + (max-min)/2
		bigger, _ := canFinishWithinHorizon(g, start, end, trains, middle)
		if bigger {
			max = middle
		} else {
			min = middle + 1
		}
	}

	_, best = canFinishWithinHorizon(g, start, end, trains, min)

	fmt.Println("time-expanded graph took total: ", time.Since(startTime))

	paths, longest, lengths, err := extractTimeExpandedPaths(best)
	if err != nil {
		return 0, nil, 0, nil, err
	}
	return min, paths, longest, lengths, nil
}

func extractTimeExpandedPaths(d *Dinic) ([]models.Path, int, []int, error) {
	paths := make([]models.Path, 0, d.Max)
	var longest int
	lengths := []int{}

	for i := 0; i < d.Max; i++ {
		path := models.Path{}
		current := d.Source
		length := 0

		for current != d.Sink {
			found := false
			currentStation, _, _ := decodeTimeExpandedNode(current, d)

			for edgeIndex := range d.Graph[current] {
				edge := &d.Graph[current][edgeIndex]
				nextStation, _, _ := decodeTimeExpandedNode(edge.To, d)

				if edge.OriginalCap == 0 || edge.OriginalCap <= edge.Capacity {
					continue
				}

				edge.Capacity++

				switch edge.Type {
				case models.TypeStart:

				case models.TypeEnd:

				case models.TypeInternal:

				case models.TypeWait:
					path = append(path, currentStation)

				case models.TypeMove:
					path = append(path, nextStation)
					length += int(edge.Cost)
				}

				current = edge.To
				found = true
				break

			}

			if !found {
				return nil, 0, nil, fmt.Errorf("Error: Something wrong when extracting paths from time-expanded graph.")
			}
		}

		lengths = append(lengths, length)
		if length > longest {
			longest = length
		}
		paths = append(paths, path)
	}

	return paths, longest, lengths, nil
}

func decodeTimeExpandedNode(nodeID models.FlowNodeID, d *Dinic) (models.StationID, models.Time, int) {
	station := models.StationID((nodeID % d.LayerSize) / 2)
	time := models.Time(nodeID / d.LayerSize)
	side := int((nodeID % d.LayerSize) % 2)
	return station, time, side
}
