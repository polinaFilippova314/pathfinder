package pathfinder

import (
	"math"
	"reflect"
	"testing"

	"pathfinder/models"
)

func TestBFSReturnsShortestDistancesFromStart(t *testing.T) {
	g := bfsTestGraph([][]uint16{
		{1, 2},
		{3},
		{3, 4},
		{5},
		{5},
		nil,
	})

	got := BFS("a", "f", g)
	want := []uint32{0, 1, 1, 2, 2, 3}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("BFS() = %#v, want %#v", got, want)
	}
}

func TestBFSUsesDirectedConnections(t *testing.T) {
	g := bfsTestGraph([][]uint16{
		{1},
		{2},
		nil,
	})

	got := BFS("c", "a", g)
	want := []uint32{math.MaxUint32, math.MaxUint32, 0}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("BFS() = %#v, want %#v", got, want)
	}
}

func TestBFSHandlesCycles(t *testing.T) {
	g := bfsTestGraph([][]uint16{
		{1},
		{2},
		{0, 3},
		nil,
	})

	got := BFS("a", "d", g)
	want := []uint32{0, 1, 2, 3}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("BFS() = %#v, want %#v", got, want)
	}
}

func TestBFSMarksUnreachableStations(t *testing.T) {
	g := bfsTestGraph([][]uint16{
		{1},
		nil,
		{3},
		nil,
	})

	got := BFS("a", "d", g)
	want := []uint32{0, 1, math.MaxUint32, math.MaxUint32}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("BFS() = %#v, want %#v", got, want)
	}
}

func bfsTestGraph(connections [][]uint16) models.Graph {
	names := []string{"a", "b", "c", "d", "e", "f"}
	stations := make([]models.Station, len(connections))
	stationMap := make(map[string]uint16, len(connections))

	for i := range connections {
		name := names[i]
		stations[i] = models.Station{Name: name}
		stationMap[name] = uint16(i)
	}

	return models.Graph{
		Stations:    stations,
		Connections: connections,
		StationMap:  stationMap,
	}
}
