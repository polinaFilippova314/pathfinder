package pathfinder

import (
	"fmt"
	"pathfinder/models"
)

func extractUsedPaths(graph [][]models.FlowEdge, source, sink models.FlowNodeID, count models.TrainCount, layerSize models.FlowNodeID, mode models.ExtractionMode) ([]models.Path, error) {
	paths := make([]models.Path, 0, count)
	var currentStation models.StationID
	var nextStation models.StationID

	for range count {
		path := models.Path{}
		current := source
		for current != sink {
			found := false
			switch mode {
			case models.ExtractTEG:
				currentStation, _, _ = decodeTEGNode(current, layerSize)
			case models.ExtractRegular:
				currentStation = models.StationID(current / 2)
			}

			for edgeIndex := range graph[current] {
				edge := &graph[current][edgeIndex]
				switch mode {
				case models.ExtractTEG:
					nextStation, _, _ = decodeTEGNode(edge.To, layerSize)
				case models.ExtractRegular:
					nextStation = models.StationID(edge.To / 2)
				}

				if edge.OriginalCap == 0 || edge.OriginalCap <= edge.Capacity {
					continue
				}

				edge.Capacity++

				switch edge.Type {
				case models.TypeStart:
					path = append(path, nextStation)
				case models.TypeEnd:
				case models.TypeInternal:
				case models.TypeWait:
					path = append(path, currentStation)
				case models.TypeMove:
					path = append(path, nextStation)
				}

				current = edge.To
				found = true
				break

			}

			if !found {
				return nil, fmt.Errorf("Error: Something wrong when extracting paths - %v", mode)
			}
		}

		paths = append(paths, path)
	}

	return paths, nil
}

func extractUsedTimedPaths(graph [][]models.FlowEdge, source, sink models.FlowNodeID, count models.TrainCount, layerSize models.FlowNodeID) ([]models.TimedPath, error) {
	paths := make([]models.TimedPath, 0, count)

	for range count {
		path := models.TimedPath{}
		current := source

		for current != sink {
			found := false

			for edgeIndex := range graph[current] {
				edge := &graph[current][edgeIndex]
				if edge.OriginalCap == 0 || edge.OriginalCap <= edge.Capacity {
					continue
				}

				edge.Capacity++

				switch edge.Type {
				case models.TypeStart, models.TypeWait, models.TypeMove:
					station, time, _ := decodeTEGNode(edge.To, layerSize)
					path = append(path, models.TimedStep{Station: station, Time: time})
				case models.TypeEnd, models.TypeInternal:
				}

				current = edge.To
				found = true
				break
			}

			if !found {
				return nil, fmt.Errorf("Error: Something wrong when extracting timed paths")
			}
		}

		paths = append(paths, path)
	}

	return paths, nil
}

func decodeTEGNode(nodeID models.FlowNodeID, layerSize models.FlowNodeID) (models.StationID, models.Time, int) {
	station := models.StationID((nodeID % layerSize) / 2)
	time := models.Time(nodeID / layerSize)
	side := int((nodeID % layerSize) % 2)
	return station, time, side
}

func parsePaths(paths []models.Path) (int, []int) {
	var longest int
	var pathLens []int

	for _, path := range paths {
		if len(path) > longest {
			longest = len(path)
		}
		pathLens = append(pathLens, len(path))
	}
	return longest, pathLens
}
