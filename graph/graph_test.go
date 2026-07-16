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
		{Name: "a", X: 1, Y: 2, Capacity: models.InfiniteCapacity},
		{Name: "b", X: 3, Y: 4, Capacity: 1},
		{Name: "c", X: 5, Y: 6, Capacity: models.InfiniteCapacity},
	}
	if !reflect.DeepEqual(got.Stations, wantStations) {
		t.Fatalf("Stations = %#v, want %#v", got.Stations, wantStations)
	}

	wantStationMap := map[string]models.StationID{"a": 0, "b": 1, "c": 2}
	if !reflect.DeepEqual(got.StationMap, wantStationMap) {
		t.Fatalf("StationMap = %#v, want %#v", got.StationMap, wantStationMap)
	}

	wantEdges := []models.GraphEdge{
		{From: 0, To: 1},
		{From: 0, To: 2},
		{From: 1, To: 2},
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
	got, err := ParseStations([]byte(" alpha , 0 , 1\nbeta, 2, 3"))
	if err != nil {
		t.Fatalf("ParseStations() error = %v, want nil", err)
	}

	want := []models.Station{
		{Name: "alpha", X: 0, Y: 1, Capacity: 1},
		{Name: "beta", X: 2, Y: 3, Capacity: 1},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ParseStations() = %#v, want %#v", got, want)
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
			wantErr: "invalid X coordinate",
		},
		{
			name:    "negative y",
			rawData: []byte("a,1,-2"),
			wantErr: "invalid Y coordinate",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireErrorContains(t, tt.wantErr, func() error {
				_, err := ParseStations(tt.rawData)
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
		_, err := ParseCoordinates(stations)
		return err
	})
}

func TestParseConnectionsValidData(t *testing.T) {
	stationMap := map[string]models.StationID{"a": 0, "b": 1, "c": 2}

	gotAdjacency, gotEdges, err := parseConnectionsNoPanic(t, []byte("a-b\na-c\nb-c\n"), stationMap)
	if err != nil {
		t.Fatalf("parseConnections() error = %v, want nil", err)
	}

	wantAdjacency := [][]models.GraphEdgeID{{0, 1}, {0, 2}, {1, 2}}
	if !reflect.DeepEqual(gotAdjacency, wantAdjacency) {
		t.Fatalf("adjacency = %#v, want %#v", gotAdjacency, wantAdjacency)
	}
	wantEdges := []models.GraphEdge{
		{From: 0, To: 1},
		{From: 0, To: 2},
		{From: 1, To: 2},
	}
	if !reflect.DeepEqual(gotEdges, wantEdges) {
		t.Fatalf("edges = %#v, want %#v", gotEdges, wantEdges)
	}
}

func TestParseConnectionsNormalizesReversedNames(t *testing.T) {
	stationMap := map[string]models.StationID{"z": 0, "a": 1}

	gotAdjacency, gotEdges, err := parseConnectionsNoPanic(t, []byte("z-a\n"), stationMap)
	if err != nil {
		t.Fatalf("parseConnections() error = %v, want nil", err)
	}

	wantAdjacency := [][]models.GraphEdgeID{{0}, {0}}
	if !reflect.DeepEqual(gotAdjacency, wantAdjacency) {
		t.Fatalf("adjacency = %#v, want %#v", gotAdjacency, wantAdjacency)
	}
	wantEdges := []models.GraphEdge{{From: 1, To: 0}}
	if !reflect.DeepEqual(gotEdges, wantEdges) {
		t.Fatalf("edges = %#v, want %#v", gotEdges, wantEdges)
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
				_, _, err := ParseConnections(tt.rawData, stationMap)
				return err
			})
		})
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

func parseConnectionsNoPanic(t *testing.T, rawData []byte, stations map[string]models.StationID) ([][]models.GraphEdgeID, []models.GraphEdge, error) {
	t.Helper()

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("parseConnections() panicked with %v, want returned error value", r)
		}
	}()

	return ParseConnections(rawData, stations)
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

func TestCreateRejectsMissingStationsAndDisconnectedGraph(t *testing.T) {
	dataStations := []byte("a, 1, 2\nb, 3, 4\nc, 5, 6")

	tests := []struct {
		name        string
		connections []byte
		start       string
		end         string
		wantErr     string
	}{
		{
			name:        "missing start",
			connections: []byte("a-b"),
			start:       "missing",
			end:         "b",
			wantErr:     "Start station does not exist",
		},
		{
			name:        "missing end",
			connections: []byte("a-b"),
			start:       "a",
			end:         "missing",
			wantErr:     "End station does not exist",
		},
		{
			name:        "no path",
			connections: []byte("a-b"),
			start:       "a",
			end:         "c",
			wantErr:     "No path between start and end",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireErrorContains(t, tt.wantErr, func() error {
				_, err := createNoPanic(t, [][]byte{dataStations, tt.connections}, tt.start, tt.end)
				return err
			})
		})
	}
}

func TestInitializeGraphBuildsUnfinalizedGraph(t *testing.T) {
	got, err := initializeGraph([][]byte{
		[]byte("a, 0, 0\nb, 1, 1"),
		[]byte("a-b"),
	})
	if err != nil {
		t.Fatalf("initializeGraph() error = %v, want nil", err)
	}

	if len(got.Stations) != 2 {
		t.Fatalf("len(Stations) = %d, want 2", len(got.Stations))
	}
	if got.Stations[0].Capacity != 1 || got.Stations[1].Capacity != 1 {
		t.Fatalf("station capacities = %d, %d; want 1, 1", got.Stations[0].Capacity, got.Stations[1].Capacity)
	}
	if got.StationMap["a"] != 0 || got.StationMap["b"] != 1 {
		t.Fatalf("StationMap = %#v, want a:0 b:1", got.StationMap)
	}
	if len(got.Edges) != 1 || got.Edges[0].From != 0 || got.Edges[0].To != 1 {
		t.Fatalf("Edges = %#v, want one edge from 0 to 1", got.Edges)
	}
}

func TestBuildStationMapMapsStationNames(t *testing.T) {
	stations := []models.Station{{Name: "alpha"}, {Name: "beta"}}

	got, err := buildStationMap(stations)
	if err != nil {
		t.Fatalf("buildStationMap() error = %v, want nil", err)
	}

	want := map[string]models.StationID{"alpha": 0, "beta": 1}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("buildStationMap() = %#v, want %#v", got, want)
	}
}

func TestParseCoordinatesMapsCoordinates(t *testing.T) {
	stations := []models.Station{
		{Name: "a", X: 7, Y: 8},
		{Name: "b", X: 9, Y: 10},
	}

	got, err := ParseCoordinates(stations)
	if err != nil {
		t.Fatalf("ParseCoordinates() error = %v, want nil", err)
	}

	want := map[models.Coordinate]models.StationID{{X: 7, Y: 8}: 0, {X: 9, Y: 10}: 1}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ParseCoordinates() = %#v, want %#v", got, want)
	}
}

func TestParseConnectionsRejectsEmptyInput(t *testing.T) {
	requireErrorContains(t, "No valid connections", func() error {
		_, _, err := ParseConnections(nil, map[string]models.StationID{"a": 0})
		return err
	})
}

func TestCheckStationsExistReturnsIDs(t *testing.T) {
	g := models.Graph{StationMap: map[string]models.StationID{"start": 1, "end": 2}}

	start, end, err := checkStationsExist("start", "end", g)
	if err != nil {
		t.Fatalf("checkStationsExist() error = %v, want nil", err)
	}
	if start != 1 || end != 2 {
		t.Fatalf("checkStationsExist() = %d, %d; want 1, 2", start, end)
	}
}

func TestCheckPathExists(t *testing.T) {
	g := models.Graph{Stations: []models.Station{{Name: "start"}, {Name: "end"}}}
	distances := []uint32{0, 1}
	if err := checkPathExists(0, 1, g, distances); err != nil {
		t.Fatalf("checkPathExists() error = %v, want nil", err)
	}

	distances[1] = ^uint32(0)
	requireErrorContains(t, "No path between start and end", func() error {
		return checkPathExists(0, 1, g, distances)
	})
}

func TestPruneStationsRemovesUnreachableStationsAndRemapsConnections(t *testing.T) {
	g := models.Graph{
		Stations: []models.Station{
			{Name: "a", Capacity: models.InfiniteCapacity},
			{Name: "b", Capacity: models.InfiniteCapacity},
			{Name: "c", Capacity: 1},
			{Name: "d", Capacity: 1},
		},
		Edges: []models.GraphEdge{
			{From: 0, To: 1},
			{From: 0, To: 2},
			{From: 1, To: 3},
		},
		Adjacency: [][]models.GraphEdgeID{{0, 1}, {0, 2}, {1}, {2}},
	}
	distanceFromStart := []uint32{0, 1, ^uint32(0), 2}
	distanceToEnd := []uint32{1, 0, ^uint32(0), ^uint32(0)}

	got, err := pruneStations(g, distanceFromStart, distanceToEnd)
	if err != nil {
		t.Fatalf("pruneStations() error = %v, want nil", err)
	}

	wantStations := []models.Station{
		{Name: "a", Capacity: models.InfiniteCapacity},
		{Name: "b", Capacity: models.InfiniteCapacity},
	}
	if !reflect.DeepEqual(got.Stations, wantStations) {
		t.Fatalf("Stations = %#v, want %#v", got.Stations, wantStations)
	}

	wantEdges := []models.GraphEdge{{From: 0, To: 1}}
	if !reflect.DeepEqual(got.Edges, wantEdges) {
		t.Fatalf("Edges = %#v, want %#v", got.Edges, wantEdges)
	}
	wantAdjacency := [][]models.GraphEdgeID{{0}, {0}}
	if !reflect.DeepEqual(got.Adjacency, wantAdjacency) {
		t.Fatalf("Adjacency = %#v, want %#v", got.Adjacency, wantAdjacency)
	}

	wantStationMap := map[string]models.StationID{"a": 0, "b": 1}
	if !reflect.DeepEqual(got.StationMap, wantStationMap) {
		t.Fatalf("StationMap = %#v, want %#v", got.StationMap, wantStationMap)
	}
}
