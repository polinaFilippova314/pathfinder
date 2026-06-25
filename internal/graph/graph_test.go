package graph

import (
	"reflect"
	"strings"
	"testing"

	"pathfinder/internal/models"
)

func TestCreateValidDataBuildsGraph(t *testing.T) {
	dataStations := []byte("a, 1, 2\nb, 3, 4\nc, 5, 6")
	dataConnections := []byte("a-b\na-c\nb-c")

	got, err := createNoPanic(t, [][]byte{dataStations, dataConnections})
	if err != nil {
		t.Fatalf("Create() error = %v, want nil", err)
	}

	wantStations := []models.Station{
		{Name: "a", X: 1, Y: 2},
		{Name: "b", X: 3, Y: 4},
		{Name: "c", X: 5, Y: 6},
	}
	if !reflect.DeepEqual(got.Stations, wantStations) {
		t.Fatalf("Stations = %#v, want %#v", got.Stations, wantStations)
	}

	wantStationMap := map[string]uint16{"a": 0, "b": 1, "c": 2}
	if !reflect.DeepEqual(got.StationMap, wantStationMap) {
		t.Fatalf("StationMap = %#v, want %#v", got.StationMap, wantStationMap)
	}

	wantCoordinateMap := map[models.Coordinate]uint16{
		{X: 1, Y: 2}: 0,
		{X: 3, Y: 4}: 1,
		{X: 5, Y: 6}: 2,
	}
	if !reflect.DeepEqual(got.CoordinateMap, wantCoordinateMap) {
		t.Fatalf("CoordinateMap = %#v, want %#v", got.CoordinateMap, wantCoordinateMap)
	}

	wantConnections := [][]uint16{{1, 2}, {2}, nil}
	if !reflect.DeepEqual(got.Connections, wantConnections) {
		t.Fatalf("Connections = %#v, want %#v", got.Connections, wantConnections)
	}

	wantConnectionMap := map[uint16][]uint16{
		0: {1, 2},
		1: {2},
	}
	if !reflect.DeepEqual(got.ConnectionMap, wantConnectionMap) {
		t.Fatalf("ConnectionMap = %#v, want %#v", got.ConnectionMap, wantConnectionMap)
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
				_, err := Create(tt.rawData)
				return err
			})
		})
	}
}

func TestParseStationsValidData(t *testing.T) {
	got, err := parseStations([]byte(" alpha , 0 , 1\nbeta, 2, 3"))
	if err != nil {
		t.Fatalf("parseStations() error = %v, want nil", err)
	}

	want := []models.Station{
		{Name: "alpha", X: 0, Y: 1},
		{Name: "beta", X: 2, Y: 3},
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
			wantErr: "Invalid station format",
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
		{
			name:    "trailing newline",
			rawData: []byte("a,1,2\n"),
			wantErr: "Invalid station format",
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
	stationMap := map[string]uint16{"a": 0, "b": 1, "c": 2}

	gotConnections, gotConnectionMap, err := parseConnectionsNoPanic(t, []byte("a-b\na-c\nb-c"), stationMap)
	if err != nil {
		t.Fatalf("parseConnections() error = %v, want nil", err)
	}

	wantConnections := [][]uint16{{1, 2}, {2}, nil}
	if !reflect.DeepEqual(gotConnections, wantConnections) {
		t.Fatalf("connections = %#v, want %#v", gotConnections, wantConnections)
	}

	wantConnectionMap := map[uint16][]uint16{
		0: {1, 2},
		1: {2},
	}
	if !reflect.DeepEqual(gotConnectionMap, wantConnectionMap) {
		t.Fatalf("connectionMap = %#v, want %#v", gotConnectionMap, wantConnectionMap)
	}
}

func TestParseConnectionsInvalidData(t *testing.T) {
	stationMap := map[string]uint16{"a": 0, "b": 1, "c": 2}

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
			wantErr: "Connection end not found",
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
			wantErr: "self",
		},
		{
			name:    "too many separators",
			rawData: []byte("a-b-c"),
			wantErr: "Could not parse connection",
		},
		{
			name:    "trailing newline",
			rawData: []byte("a-b\n"),
			wantErr: "Could not parse connection",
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

func createNoPanic(t *testing.T, rawData [][]byte) (models.Graph, error) {
	t.Helper()

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Create() panicked with %v, want returned error value", r)
		}
	}()

	return Create(rawData)
}

func parseConnectionsNoPanic(t *testing.T, rawData []byte, stations map[string]uint16) ([][]uint16, map[uint16][]uint16, error) {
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
