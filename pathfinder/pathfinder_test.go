package pathfinder

import (
	"math"
	"reflect"
	"testing"

	"pathfinder/models"
)

func TestBFSReturnsShortestDistancesFromStart(t *testing.T) {
	g := bfsTestGraph([][]models.StationID{
		{1, 2},
		{3},
		{3, 4},
		{5},
		{5},
		nil,
	})

	got, err := BFS(0, 5, g)
	if err != nil {
		t.Fatalf("BFS() error = %v, want nil", err)
	}
	want := []uint32{0, 1, 1, 2, 2, 3}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("BFS() = %#v, want %#v", got, want)
	}
}

func TestBFSTraversesUndirectedConnectionsWhenStoredBothWays(t *testing.T) {
	g := bfsTestGraph([][]models.StationID{
		{1},
		{0, 2},
		{1},
	})

	got, err := BFS(2, 0, g)
	if err != nil {
		t.Fatalf("BFS() error = %v, want nil", err)
	}
	want := []uint32{2, 1, 0}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("BFS() = %#v, want %#v", got, want)
	}
}

func TestBFSHandlesCycles(t *testing.T) {
	g := bfsTestGraph([][]models.StationID{
		{1},
		{2},
		{0, 3},
		nil,
	})

	got, err := BFS(0, 3, g)
	if err != nil {
		t.Fatalf("BFS() error = %v, want nil", err)
	}
	want := []uint32{0, 1, 1, 2}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("BFS() = %#v, want %#v", got, want)
	}
}

func TestBFSMarksUnreachableStations(t *testing.T) {
	g := bfsTestGraph([][]models.StationID{
		{1},
		nil,
		{3},
		nil,
	})

	got, err := BFS(0, 3, g)
	if err != nil {
		t.Fatalf("BFS() error = %v, want nil", err)
	}
	want := []uint32{0, 1, math.MaxUint32, math.MaxUint32}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("BFS() = %#v, want %#v", got, want)
	}
}

func TestBFSReturnsErrorForInvalidAdjacency(t *testing.T) {
	g := models.Graph{
		Stations: []models.Station{
			{Name: "a"},
			{Name: "b"},
		},
		GraphEdges: []models.GraphEdge{
			{From: 1, To: 1, Cost: 1, Cap: 1},
		},
		Adjacent: [][]models.GraphEdgeID{{0}, nil},
	}

	_, err := BFS(0, 1, g)
	if err == nil {
		t.Fatal("BFS() error = nil, want error")
	}
}

func bfsTestGraph(connections [][]models.StationID) models.Graph {
	names := []string{"a", "b", "c", "d", "e", "f"}
	stations := make([]models.Station, len(connections))
	stationMap := make(map[string]models.StationID, len(connections))
	graphEdges := []models.GraphEdge{}
	adjacent := make([][]models.GraphEdgeID, len(connections))

	for i := range connections {
		name := names[i]
		stations[i] = models.Station{Name: name}
		stationMap[name] = models.StationID(i)

		for _, to := range connections[i] {
			edgeID := models.GraphEdgeID(len(graphEdges))
			graphEdges = append(graphEdges, models.GraphEdge{
				From: models.StationID(i),
				To:   to,
				Cost: 1,
				Cap:  1,
			})
			adjacent[i] = append(adjacent[i], edgeID)
			adjacent[to] = append(adjacent[to], edgeID)
		}
	}

	return models.Graph{
		Stations:    stations,
		GraphEdges:  graphEdges,
		Connections: connections,
		Adjacent:    adjacent,
		StationMap:  stationMap,
	}
}
