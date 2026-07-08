package pathfinder

import (
	"fmt"
	"pathfinder/models"
	"time"
)

func buildTEG(g models.Graph, start, end models.StationID, trains models.Capacity, horizon models.Time) *Dinic {
	maxLayers := horizon + 1
	layerSize := models.FlowNodeID(len(g.Stations) * 2)

	source := models.FlowNodeID(int(maxLayers) * int(layerSize))
	sink := source + 1
	d := NewDinic(int(sink + 1))
	d.Source = source
	d.Sink = sink
	d.LayerSize = layerSize

	d.AddEdge(source, inTEG(start, 0, layerSize), 0, 0, trains, models.TypeStart)

	for time := models.Time(0); time <= horizon; time++ {

		d.AddEdge(outTEG(end, time, layerSize), sink, 0, 0, trains, models.TypeEnd)

		for stationID, station := range g.Stations {
			d.AddEdge(
				inTEG(models.StationID(stationID), time, layerSize),
				outTEG(models.StationID(stationID), time, layerSize),
				0,
				0,
				station.Capacity,
				models.TypeInternal,
			)
			if time < horizon {
				d.AddEdge(
					outTEG(models.StationID(stationID), time, layerSize),
					inTEG(models.StationID(stationID), time+1, layerSize),
					0,
					0,
					station.Capacity,
					models.TypeWait,
				)
			}
		}

		for edgeID, edge := range g.GraphEdges {
			infoID := models.FlowInfoID(edgeID)
			arrivalTime := time + edge.Cost
			if arrivalTime > horizon {
				continue
			}
			d.AddEdge(
				outTEG(edge.From, time, layerSize),
				inTEG(edge.To, arrivalTime, layerSize),
				models.Cost(edge.Cost),
				infoID,
				edge.Cap,
				models.TypeMove,
			)
			d.AddEdge(
				outTEG(edge.To, time, layerSize),
				inTEG(edge.From, arrivalTime, layerSize),
				models.Cost(edge.Cost),
				infoID,
				edge.Cap,
				models.TypeMove,
			)
		}
	}
	return d
}

func inTEG(id models.StationID, time models.Time, layerSize models.FlowNodeID) models.FlowNodeID {
	return models.FlowNodeID(id)*2 + models.FlowNodeID(time)*models.FlowNodeID(layerSize)
}

func outTEG(id models.StationID, time models.Time, layerSize models.FlowNodeID) models.FlowNodeID {
	return inTEG(id, time, layerSize) + 1
}

func checkFinish(g models.Graph, start, end models.StationID, trains models.Capacity, horizon models.Time) (bool, *Dinic) {
	d := buildTEG(g, start, end, trains, horizon)
	result := d.MaxFlow(d.Source, d.Sink)
	return result >= int(trains), d
}

func TEG(g models.Graph, start, end models.StationID, trains models.Capacity, min, max models.Time) (models.Time, []models.Path, int, []int, error) {

	startTime := time.Now()

	var best *Dinic
	var middle models.Time

	for min < max {
		middle = min + (max-min)/2
		bigger, _ := checkFinish(g, start,end,trains,middle)
		if bigger {
			max = middle
		} else {
			min = middle + 1
		}
	}

		_ , best = checkFinish(g, start,end,trains,min)


	fmt.Println("TEG took total: ", time.Since(startTime))

	paths, longest, lengths, err := ExtractTEGPaths(best)
	if err != nil {
		return 0, nil, 0, nil, err
	}
	return min, paths, longest, lengths, nil
}

func ExtractTEGPaths(d *Dinic) ([]models.Path, int, []int, error) {
	paths := make([]models.Path, 0, d.Max)
	var longest int
	lengths := []int{}

	for i := 0; i < d.Max; i++ {
		path := models.Path{}
		current := d.Source
		length := 0

		for current != d.Sink {
			found := false
			cStation, _, _ := decodeTEG(current, d)

			for edgeIndex := range d.Graph[current] {
				edge := &d.Graph[current][edgeIndex]
				nStation,_,_ := decodeTEG(edge.To, d)

				if edge.OCap == 0 || edge.OCap <= edge.Cap {
					continue
				}

				edge.Cap++

				switch edge.Type {
					case models.TypeStart:

					case models.TypeEnd:

					case models.TypeInternal:

					case models.TypeWait:
						path = append(path, cStation)

					case models.TypeMove:
						path = append(path, nStation)
						length += int(edge.Cost)
				}

				current = edge.To
				found = true
				break

			}

			if !found {
				return nil, 0, nil, fmt.Errorf("Error: Something wrong when extracting paths from TEG.")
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

func decodeTEG(c models.FlowNodeID, d *Dinic) (models.StationID, models.Time, int) {
	station := models.StationID((c%d.LayerSize) / 2)
	time := models.Time(c/d.LayerSize)
	side := int((c%d.LayerSize) % 2)
	return station, time, side
}
