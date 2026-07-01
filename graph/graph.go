package graph

import (
	"fmt"
	"pathfinder/models"
)

func Create(rawData [][]byte) (models.Graph, error) {

	graph := models.Graph{}

	if len(rawData) != 2 {
		return graph, fmt.Errorf("Invalid number of data blocks: %v", len(rawData))
	}

	stations, err := parseStations(rawData[0])
	if err != nil {
		return graph, err
	}
	graph.Stations = stations

	stationMap, err := buildStationMap(stations)
	if err != nil {
		return graph, err
	}
	graph.StationMap = stationMap

	connections, connMap, err := parseConnections(rawData[1], graph.StationMap)
	if err != nil {
		return graph, err
	}
	graph.ConnectionMap = connMap
	graph.Connections = connections

	coordMap, err := parseCoordinates(stations)
	if err != nil {
		return graph, err
	}
	graph.CoordinateMap = coordMap

	edges, adjacents, err := parseEdges(graph.Connections, graph.Stations)
	if err != nil {
		return graph, err
	}

	graph.Adjacent = adjacents
	graph.GraphEdges = edges

	return graph, nil
}
