package graph

import (
	"pathfinder/internal/models"
)

func Create(rawData [][]byte) (models.Graph, error) {
	graph := models.Graph{}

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

	return graph, nil
}
