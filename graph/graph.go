package graph

import (
	"fmt"
	"math"
	"pathfinder/models"
	"pathfinder/pathfinder"
	"time"
)

func Create(rawData [][]byte, startName string, endName string) (models.Graph, error) {
	current := time.Now()
	g, err := initializeGraph(rawData)
	fmt.Println("Graph initialization took:", time.Since(current))
	if err != nil {
		return g, err
	}

	start, end, err := checkStationsExist(startName, endName, g)
	if err != nil {
		return g, err
	}

	g.Stations[start].Capacity = models.Capacity(uint32(math.MaxUint32))
	g.Stations[end].Capacity = models.Capacity(uint32(math.MaxUint32))

	current = time.Now()
	g.DistanceFromStart, err = pathfinder.BFS(start, end, g)
	if err != nil {
		return g, err
	}

	g.DistanceToEnd, err = pathfinder.BFS(end, start, g)
	if err != nil {
		return g, err
	}
fmt.Println("Initial BFSes took:", time.Since(current))
	err = checkPathExists(start,end,g)
	if err != nil {
		return g, err
	}

	newGraph, err := pruneStations(g)
	if err != nil {
		return g, err
	}
	g = newGraph

	g, err = finalizeGraph(g)
	if err != nil {
		return g, err
	}

	return g, nil
}

func initializeGraph(rawData [][]byte) (models.Graph, error) {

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

	edges, adjacents, err := parseEdges(graph.Connections, graph.Stations)
	if err != nil {
		return graph, err
	}

	graph.Adjacent = adjacents
	graph.GraphEdges = edges

	return graph, nil
}

func finalizeGraph(g models.Graph) (models.Graph, error){

	coordMap, err := parseCoordinates(g.Stations)
	if err != nil {
		return g, err
	}
	g.CoordinateMap = coordMap

	edges, adjacents, err := parseEdges(g.Connections, g.Stations)
	if err != nil {
		return g, err
	}

	g.Adjacent = adjacents
	g.GraphEdges = edges

	return g, nil
}


func checkStationsExist(startString string, endString string, g models.Graph) (models.StationID, models.StationID, error) {
	start, exists := g.StationMap[startString]
	if !exists {
		return 0, 0, fmt.Errorf("Error: Start station does not exist - %v", start)
	}
	end, exists := g.StationMap[endString]
	if !exists {
		return 0, 0, fmt.Errorf("Error: End station does not exist - %v", end)
	}
	return start, end, nil
}

func checkPathExists(start models.StationID, end models.StationID, g models.Graph) error {
	if g.DistanceFromStart[end] == math.MaxUint32 {
		return fmt.Errorf("Error: No path between start and end stations [%v] - [%v]", start, end)
	}
	return nil
}
