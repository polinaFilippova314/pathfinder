package pathfinder

import (
	"fmt"
	"pathfinder/models"
	"time"
)

// stations need to be split into in(station, time) and out(station, time) because of dinic edge splitting
// station capacity is in(station,time) -> out(station, time) cap = station.Capacity, for if we add higher capacity stations later
// we eneed wait stations, out(station time) -> in(station, time +1), cap = station.Capactity
// move(a,time) -> in(b, time+edge.Cost), cap = edge.Cap
// source -> in(start,0), cap = trains - start loads all trains at time 0
// out(end, time) -> sink, cap= trains, for every t <= horizon, so sink can take trains at any time.
// run dinic, maxFlow >= trains, we can finish in time in this horizon. Binary for the exact finish horizon.
//
// extract used paths.

func buildTEG(g models.Graph, start, end models.StationID, trains models.Capacity, horizon models.Time) (*Dinic, models.FlowNodeID, models.FlowNodeID) {
	current := time.Now()
	maxLayers := horizon + 1
	layerSize := uint32(len(g.Stations)*2)

	source := models.FlowNodeID(int(maxLayers)*int(layerSize))
	sink := source + 1
	d := NewDinic(int(sink+1))

	d.AddEdge(source, inTEG(start, 0, layerSize),0,0,trains)

	for time := models.Time(0); time <= horizon; time++ {

	d.AddEdge(outTEG(end, time, layerSize), sink, 0,0,trains)

	for stationID, station := range g.Stations {
		d.AddEdge(
			inTEG(models.StationID(stationID), time, layerSize),
			outTEG(models.StationID(stationID), time, layerSize),
			0,
			0,
			station.Capacity,
		)
		if time < horizon {
			d.AddEdge(
				outTEG(models.StationID(stationID), time, layerSize),
				inTEG(models.StationID(stationID), time+1, layerSize),
				0,
				0,
				station.Capacity,
			)
		}
}

	for edgeID, edge := range g.GraphEdges {
		infoID := models.FlowInfoID(edgeID)
		arrivalTime := time + edge.Cost
		if arrivalTime > horizon {continue}
		d.AddEdge(
			outTEG(edge.From, time, layerSize),
			inTEG(edge.To, arrivalTime, layerSize),
			models.Cost(edge.Cost),
			infoID,
			edge.Cap,
		)
  		d.AddEdge(
              outTEG(edge.To, time, layerSize),
              inTEG(edge.From, arrivalTime, layerSize),
              models.Cost(edge.Cost),
              infoID,
              edge.Cap,
          )
	}
	}
	fmt.Println("TEG Initialization took:", time.Since(current))
	return d, source, sink
}

func inTEG(id models.StationID, time models.Time, layerSize uint32) models.FlowNodeID {
	return models.FlowNodeID(id)*2+models.FlowNodeID(time)*models.FlowNodeID(layerSize)
}

func outTEG(id models.StationID, time models.Time, layerSize uint32) models.FlowNodeID {
	return inTEG(id, time, layerSize) + 1
}

func checkFinish(g models.Graph, start, end models.StationID, trains models.Capacity, horizon models.Time) bool {
	current := time.Now()
	d, source, sink := buildTEG(g, start,end, trains, horizon)
	result := d.MaxFlow(source,sink)
	edges := 0
  	for _, adj := range d.Graph {
  		edges += len(adj)
  	}
 fmt.Printf(
  		"TEG h=%d nodes=%d edges=%d\n",
  		horizon,
  		len(d.Graph),
  		edges,
  	)
	fmt.Println("Current TEG check took:", time.Since(current))
	return result >= int(trains)
}

func TEG(g models.Graph, start, end models.StationID, trains models.Capacity, min,max models.Time) models.Time {
	var middle models.Time
	for min < max {
		middle = (max + min) / 2
		if checkFinish(g, start, end, trains, middle) {
			max = middle
		} else {
			min = middle+1
		}
	}
	return min
}

func (d *Dinic) extractTEGPaths(source, sink, layerSize models.FlowNodeID, maxFlow int) ([]models.Path, int, []int, error) {
	paths := make([]models.Path, 0, maxFlow)
	var longest int
	lengths := []int{}

	for i := 0; i < maxFlow; i++ {
		path := models.Path{}
		current := source
		length := 0

		for current != sink {
			found := false
			for edgeIndex := range d.Graph[current] {
				edge := &d.Graph[current][edgeIndex]

				if edge.OCap == 0 || edge.OCap <= edge.Cap {
					continue
				}
				edge.Cap++
				if edge.Cost > 0 {
				nextStation := models.StationID((edge.To % models.FlowNodeID(layerSize))/2)
				path = append(path, nextStation)
				}
				length += int(edge.Cost)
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
