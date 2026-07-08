package graph

import (
	"reflect"
	"strings"
	"testing"

	"pathfinder/models"
)

func TestCreateValidDataBuildsGraph(t *testing.T) {
	dataStations := []byte("a, 1, 2\nb, 3, 4\nc, 5, 6")
	dataConnections := []byte("a-b\na-c\nb-c")

	got, err := createNoPanic(t, [][]byte{dataStations, dataConnections}, "a", "c")
	if err != nil {
		t.Fatalf("Create() error = %v, want nil", err)
	}

	wantStations := []models.Station{
		{Name: "a", X: 1, Y: 2, Capacity: 1},
		{Name: "b", X: 3, Y: 4, Capacity: 1},
		{Name: "c", X: 5, Y: 6, Capacity: 1},
	}
	if !reflect.DeepEqual(got.Stations, wantStations) {
		t.Fatalf("Stations = %#v, want %#v", got.Stations, wantStations)
	}

	wantStationMap := map[string]models.StationID{"a": 0, "b": 1, "c": 2}
	if !reflect.DeepEqual(got.StationMap, wantStationMap) {
		t.Fatalf("StationMap = %#v, want %#v", got.StationMap, wantStationMap)
	}

	wantCoordinateMap := map[models.Coordinate]models.StationID{
		{X: 1, Y: 2}: 0,
		{X: 3, Y: 4}: 1,
		{X: 5, Y: 6}: 2,
	}
	if !reflect.DeepEqual(got.CoordinateMap, wantCoordinateMap) {
		t.Fatalf("CoordinateMap = %#v, want %#v", got.CoordinateMap, wantCoordinateMap)
	}

	wantConnections := [][]models.StationID{{1, 2}, {2}, nil}
	if !reflect.DeepEqual(got.Connections, wantConnections) {
		t.Fatalf("Connections = %#v, want %#v", got.Connections, wantConnections)
	}

	wantConnectionMap := map[models.StationID][]models.StationID{
		0: {1, 2},
		1: {2},
	}
	if !reflect.DeepEqual(got.ConnectionMap, wantConnectionMap) {
		t.Fatalf("ConnectionMap = %#v, want %#v", got.ConnectionMap, wantConnectionMap)
	}

	wantEdges := []models.GraphEdge{
		{From: 0, To: 1, Cost: 1, Capacity: 1},
		{From: 0, To: 2, Cost: 1, Capacity: 1},
		{From: 1, To: 2, Cost: 1, Capacity: 1},
	}
	if !reflect.DeepEqual(got.Edges, wantEdges) {
		t.Fatalf("Edges = %#v, want %#v", got.Edges, wantEdges)
	}

	wantAdjacency := [][]models.GraphEdgeID{{0, 1}, {0, 2}, {1, 2}}
	if !reflect.DeepEqual(got.Adjacency, wantAdjacency) {
		t.Fatalf("Adjacency = %#v, want %#v", got.Adjacency, wantAdjacency)
	}
}

func TestCreateRejectsWrongRawDataSections(t *testing.T) {
	tests := []struct {
		name    string
		rawData [][]byte
	}{
		{
			name:    "nil",
			rawData: nil,
		},
		{
			name:    "empty",
			rawData: [][]byte{},
		},
		{
			name:    "one section",
			rawData: [][]byte{[]byte("a, 1, 2")},
		},
		{
			name: "extra section",
			rawData: [][]byte{
				[]byte("a, 1, 2\nb, 3, 4"),
				[]byte("a-b"),
				[]byte("extra"),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireError(t, func() error {
				_, err := Create(tt.rawData, "a", "b")
				return err
			})
		})
	}
}

func TestParseStationsValidData(t *testing.T) {
	got, err := parseStations([]byte(" alpha , 0 , 1\nbeta, 2, 3\n"))
	if err != nil {
		t.Fatalf("parseStations() error = %v, want nil", err)
	}

	want := []models.Station{
		{Name: "alpha", X: 0, Y: 1, Capacity: 1},
		{Name: "beta", X: 2, Y: 3, Capacity: 1},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parseStations() = %#v, want %#v", got, want)
	}
}

func TestParseStationsInvalidData(t *testing.T) {
	tests := []struct {
		name    string
		rawData []byte
		wantErr string
	}{
		{
			name:    "empty input",
			rawData: []byte(""),
			wantErr: "No valid stations",
		},
		{
			name:    "missing field",
			rawData: []byte("a,1"),
			wantErr: "Invalid station format",
		},
		{
			name:    "too many fields",
			rawData: []byte("a,1,2,extra"),
			wantErr: "Invalid station format",
		},
		{
			name:    "empty name",
			rawData: []byte(",1,2"),
			wantErr: "Empty station field",
		},
		{
			name:    "empty x",
			rawData: []byte("a,,2"),
			wantErr: "Empty station field",
		},
		{
			name:    "empty y",
			rawData: []byte("a,1,"),
			wantErr: "Empty station field",
		},
		{
			name:    "non integer x",
			rawData: []byte("a,nope,2"),
			wantErr: "Could not convert to int",
		},
		{
			name:    "non integer y",
			rawData: []byte("a,1,nope"),
			wantErr: "Could not convert to int",
		},
		{
			name:    "negative x",
			rawData: []byte("a,-1,2"),
			wantErr: "X coordinate is negative",
		},
		{
			name:    "negative y",
			rawData: []byte("a,1,-2"),
			wantErr: "Y coordinate is negative",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireErrorContains(t, tt.wantErr, func() error {
				_, err := parseStations(tt.rawData)
				return err
			})
		})
	}
}

func TestBuildStationMapRejectsDuplicateStationNames(t *testing.T) {
	stations := []models.Station{
		{Name: "a", X: 1, Y: 2},
		{Name: "a", X: 3, Y: 4},
	}

	requireErrorContains(t, "Two stations have the same name", func() error {
		_, err := buildStationMap(stations)
		return err
	})
}

func TestParseCoordinatesRejectsDuplicateCoordinates(t *testing.T) {
	stations := []models.Station{
		{Name: "a", X: 1, Y: 2},
		{Name: "b", X: 1, Y: 2},
	}

	requireErrorContains(t, "Second station existing coordinates", func() error {
		_, err := parseCoordinates(stations)
		return err
	})
}

func TestParseConnectionsValidData(t *testing.T) {
	stationMap := map[string]models.StationID{"a": 0, "b": 1, "c": 2}

	gotConnections, gotConnectionMap, err := parseConnectionsNoPanic(t, []byte("a-b\na-c\nb-c\n"), stationMap)
	if err != nil {
		t.Fatalf("parseConnections() error = %v, want nil", err)
	}

	wantConnections := [][]models.StationID{{1, 2}, {2}, nil}
	if !reflect.DeepEqual(gotConnections, wantConnections) {
		t.Fatalf("connections = %#v, want %#v", gotConnections, wantConnections)
	}

	wantConnectionMap := map[models.StationID][]models.StationID{
		0: {1, 2},
		1: {2},
	}
	if !reflect.DeepEqual(gotConnectionMap, wantConnectionMap) {
		t.Fatalf("connectionMap = %#v, want %#v", gotConnectionMap, wantConnectionMap)
	}
}

func TestParseConnectionsNormalizesReversedNames(t *testing.T) {
	stationMap := map[string]models.StationID{"z": 0, "a": 1}

	gotConnections, gotConnectionMap, err := parseConnectionsNoPanic(t, []byte("z-a\n"), stationMap)
	if err != nil {
		t.Fatalf("parseConnections() error = %v, want nil", err)
	}

	wantConnections := [][]models.StationID{nil, {0}}
	if !reflect.DeepEqual(gotConnections, wantConnections) {
		t.Fatalf("connections = %#v, want %#v", gotConnections, wantConnections)
	}

	wantConnectionMap := map[models.StationID][]models.StationID{
		1: {0},
	}
	if !reflect.DeepEqual(gotConnectionMap, wantConnectionMap) {
		t.Fatalf("connectionMap = %#v, want %#v", gotConnectionMap, wantConnectionMap)
	}
}

func TestParseConnectionsInvalidData(t *testing.T) {
	stationMap := map[string]models.StationID{"a": 0, "b": 1, "c": 2}

	tests := []struct {
		name    string
		rawData []byte
		wantErr string
	}{
		{
			name:    "missing separator",
			rawData: []byte("ab"),
			wantErr: "Could not parse connection",
		},
		{
			name:    "empty start",
			rawData: []byte("-b"),
			wantErr: "Connection start not found",
		},
		{
			name:    "empty end",
			rawData: []byte("a-"),
			wantErr: "Connection start not found",
		},
		{
			name:    "unknown start",
			rawData: []byte("aa-b"),
			wantErr: "Connection start not found",
		},
		{
			name:    "unknown end",
			rawData: []byte("a-x"),
			wantErr: "Connection end not found",
		},
		{
			name:    "duplicate connection",
			rawData: []byte("a-b\na-b"),
			wantErr: "Duplicate connection",
		},
		{
			name:    "reversed duplicate connection",
			rawData: []byte("a-b\nb-a"),
			wantErr: "Duplicate connection",
		},
		{
			name:    "self loop",
			rawData: []byte("a-a"),
			wantErr: "same",
		},
		{
			name:    "hyphenated end station does not exist",
			rawData: []byte("a-b-c"),
			wantErr: "Connection end not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireErrorContains(t, tt.wantErr, func() error {
				_, _, err := parseConnections(tt.rawData, stationMap)
				return err
			})
		})
	}
}

func TestParseEdgesBuildsSharedUndirectedAdjacency(t *testing.T) {
	stations := []models.Station{
		{Name: "a", X: 0, Y: 0, Capacity: 1},
		{Name: "b", X: 1, Y: 0, Capacity: 1},
		{Name: "c", X: 2, Y: 0, Capacity: 1},
	}
	connections := [][]models.StationID{{1}, nil, nil}

	gotEdges, gotAdjacency, err := parseEdges(connections, stations)
	if err != nil {
		t.Fatalf("parseEdges() error = %v, want nil", err)
	}

	wantEdges := []models.GraphEdge{
		{From: 0, To: 1, Cost: 1, Capacity: 1},
	}
	if !reflect.DeepEqual(gotEdges, wantEdges) {
		t.Fatalf("edges = %#v, want %#v", gotEdges, wantEdges)
	}

	wantAdjacency := [][]models.GraphEdgeID{{0}, {0}, nil}
	if !reflect.DeepEqual(gotAdjacency, wantAdjacency) {
		t.Fatalf("adjacency = %#v, want %#v", gotAdjacency, wantAdjacency)
	}
}

func TestParseEdgesKeepsDisconnectedStations(t *testing.T) {
	stations := []models.Station{
		{Name: "a", X: 0, Y: 0, Capacity: 1},
		{Name: "b", X: 1, Y: 0, Capacity: 1},
		{Name: "c", X: 2, Y: 0, Capacity: 1},
	}
	connections := [][]models.StationID{{1}, nil, nil}

	_, gotAdjacency, err := parseEdges(connections, stations)
	if err != nil {
		t.Fatalf("parseEdges() error = %v, want nil", err)
	}

	if gotAdjacency[2] != nil {
		t.Fatalf("adjacency[2] = %#v, want nil for disconnected station", gotAdjacency[2])
	}
}

func requireError(t *testing.T, fn func() error) {
	t.Helper()

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("panicked with %v; want an error", r)
		}
	}()

	if err := fn(); err == nil {
		t.Fatal("got nil error, want an error")
	}
}

func createNoPanic(t *testing.T, rawData [][]byte, startName string, endName string) (models.Graph, error) {
	t.Helper()

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Create() panicked with %v, want returned error value", r)
		}
	}()

	return Create(rawData, startName, endName)
}

func parseConnectionsNoPanic(t *testing.T, rawData []byte, stations map[string]models.StationID) ([][]models.StationID, map[models.StationID][]models.StationID, error) {
	t.Helper()

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("parseConnections() panicked with %v, want returned error value", r)
		}
	}()

	return parseConnections(rawData, stations)
}

func requireErrorContains(t *testing.T, want string, fn func() error) {
	t.Helper()

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("panicked with %v; want error containing %q", r, want)
		}
	}()

	err := fn()
	if err == nil {
		t.Fatalf("got nil error, want error containing %q", want)
	}
	if !strings.Contains(err.Error(), want) {
		t.Fatalf("error = %q, want substring %q", err.Error(), want)
	}
}
