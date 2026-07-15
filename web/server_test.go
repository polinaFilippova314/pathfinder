package web

import (
	"bytes"
	"html/template"
	"reflect"
	"slices"
	"strings"
	"testing"

	graphpkg "pathfinder/graph"
	"pathfinder/models"
	"pathfinder/parser"
	pathfinderpkg "pathfinder/pathfinder"
	"pathfinder/scheduler"
)

func TestIndexReflectsCoordinateSelection(t *testing.T) {
	tmpl, err := template.ParseFiles("index.html")
	if err != nil {
		t.Fatalf("ParseFiles() error = %v", err)
	}

	for _, coordinateBased := range []bool{false, true} {
		var output bytes.Buffer
		if err := tmpl.ExecuteTemplate(&output, "index.html", PageData{CoordinateBased: coordinateBased}); err != nil {
			t.Fatalf("ExecuteTemplate() error = %v", err)
		}
		checked := strings.Contains(output.String(), `id="coordinates" value="true" checked`)
		if checked != coordinateBased {
			t.Fatalf("coordinate checkbox checked = %t, want %t", checked, coordinateBased)
		}
	}
}

func TestGraphCoordinatesFollowDisplayMode(t *testing.T) {
	graph := models.Graph{
		Stations: []models.Station{
			{Name: "start", X: 10, Y: 10},
			{Name: "middle", X: 50, Y: 50},
			{Name: "end", X: 90, Y: 10},
			{Name: "unused", X: 50, Y: 90},
		},
		Edges: []models.GraphEdge{
			{From: 0, To: 1, Cost: 1, Capacity: 1},
			{From: 1, To: 2, Cost: 1, Capacity: 1},
			{From: 1, To: 3, Cost: 1, Capacity: 1},
		},
		Adjacency:  [][]models.GraphEdgeID{{0}, {0, 1, 2}, {1}, {2}},
		StationMap: map[string]models.StationID{"start": 0, "middle": 1, "end": 2, "unused": 3},
	}
	app := Application{
		Cfg: Config{Start: "start", End: "end", Mode: "mcmf", Graph: graph},
		TrainTurns: []models.Turn{
			{MovingTrains: []string{"T1-middle"}},
			{MovingTrains: []string{"T1-end"}},
		},
		Paths: []models.Path{{0, 1, 2}},
	}

	app.Cfg.CoordinateBased = true
	used, unused, _, unusedEdges, _ := app.formatGraphForOutput()
	wantOriginal := []uint16{10, 10, 0, 90, 10, 0, 50, 50, 0}
	if !reflect.DeepEqual(used, wantOriginal) {
		t.Fatalf("coordinate-based used coordinates = %v, want originals %v", used, wantOriginal)
	}
	if want := []uint16{50, 90, 0}; !reflect.DeepEqual(unused, want) {
		t.Fatalf("coordinate-based unused coordinates = %v, want %v", unused, want)
	}
	if len(unusedEdges) != 2 {
		t.Fatalf("coordinate-based unused edge indexes = %v, want one edge", unusedEdges)
	}
	if startCount, endCount := app.endpointVertexCounts(); startCount != 1 || endCount != 1 {
		t.Fatalf("endpoint vertex counts = %d, %d; want 1, 1", startCount, endCount)
	}

	app.Cfg.CoordinateBased = false
	used, unused, _, unusedEdges, _ = app.formatGraphForOutput()
	if reflect.DeepEqual(used, wantOriginal) {
		t.Fatalf("normalized used coordinates = %v, want normalized layers", used)
	}
	if len(unused) != 0 || len(unusedEdges) != 0 {
		t.Fatalf("normalized unused graph = %v, %v; want omitted", unused, unusedEdges)
	}
}

func TestTEGNormalizedLayoutKeepsThreeRouteLanesForTestTwo(t *testing.T) {
	rawData, err := parser.ReadData("../data/2_test.txt")
	if err != nil {
		t.Fatalf("ReadData() error = %v", err)
	}
	graph, err := graphpkg.Create(rawData, "jungle", "desert")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	_, horizon, timedPaths, err := pathfinderpkg.SolveTimeExpandedGraph(graph, "jungle", "desert", 10)
	if err != nil {
		t.Fatalf("SolveTimeExpandedGraph() error = %v", err)
	}
	turns, err := scheduler.TEGTurns(timedPaths, horizon, graph)
	if err != nil {
		t.Fatalf("TEGTurns() error = %v", err)
	}

	app := Application{
		Cfg: Config{
			Start: "jungle",
			End:   "desert",
			Mode:  "teg",
			Graph: graph,
		},
		TrainTurns: turns,
		Paths:      stationPathsFromTimed(timedPaths),
		TimedPaths: timedPaths,
	}
	seenStations := app.findSeenStations()
	startID := graph.StationMap[app.Cfg.Start]
	endID := graph.StationMap[app.Cfg.End]
	coordinates := normalizeTEGCoordinates(graph, startID, endID, seenStations, app.Paths)
	yLevels := make(map[uint16]struct{})
	for stationID, seen := range seenStations {
		if seen && models.StationID(stationID) != startID && models.StationID(stationID) != endID {
			yLevels[coordinates[stationID].Y] = struct{}{}
		}
	}
	if len(yLevels) != 3 {
		t.Fatalf("TEG normalized route Y levels = %v, want 3 distinct levels", yLevels)
	}
}

func TestTEGStationLanesSplitOnlyForDistinctNewBranches(t *testing.T) {
	tests := []struct {
		name         string
		stationCount int
		end          models.StationID
		paths        []models.Path
		wantLanes    int
		want         map[models.StationID]int
	}{
		{
			name:         "two new branches split",
			stationCount: 5,
			end:          4,
			paths:        []models.Path{{0, 1, 2, 4}, {0, 1, 3, 4}},
			wantLanes:    2,
			want:         map[models.StationID]int{1: 0, 2: 0, 3: 1},
		},
		{
			name:         "merge follows unbranched parent",
			stationCount: 6,
			end:          5,
			paths:        []models.Path{{0, 1, 3, 5}, {0, 2, 3, 5}, {0, 2, 4, 5}},
			wantLanes:    2,
			want:         map[models.StationID]int{1: 0, 2: 1, 3: 0, 4: 1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lanes, laneCount := tegStationLanes(tt.stationCount, tt.paths, 0, tt.end)
			if laneCount != tt.wantLanes {
				t.Fatalf("lane count = %d, want %d", laneCount, tt.wantLanes)
			}
			for stationID, wantLane := range tt.want {
				if lanes[stationID] != wantLane {
					t.Fatalf("station %d lane = %d, want %d", stationID, lanes[stationID], wantLane)
				}
			}
		})
	}
}

func TestNonTEGStationLanesKeepConnectedPathsTogether(t *testing.T) {
	paths := []models.Path{{0, 1, 2, 4}, {0, 3, 2, 4}}
	lanes, laneCount := usedStationLanes(5, paths, 0, 4)
	if laneCount != 1 {
		t.Fatalf("lane count = %d, want 1", laneCount)
	}
	for _, stationID := range []models.StationID{1, 2, 3} {
		if lanes[stationID] != 0 {
			t.Fatalf("station %d lane = %d, want 0", stationID, lanes[stationID])
		}
	}
}

func TestTEGGraphUsesOnlyMovementEventLayers(t *testing.T) {
	app := Application{
		Cfg: Config{
			Start:           "start",
			End:             "end",
			Mode:            "teg",
			CoordinateBased: true,
			Graph: models.Graph{
				Stations: []models.Station{
					{Name: "start", X: 0, Y: 0},
					{Name: "middle", X: 5, Y: 0},
					{Name: "end", X: 8, Y: 0},
				},
				Edges: []models.GraphEdge{
					{From: 0, To: 1, Cost: 1, Capacity: 1},
					{From: 1, To: 2, Cost: 1, Capacity: 1},
				},
				Adjacency:  [][]models.GraphEdgeID{{0}, {0, 1}, {1}},
				StationMap: map[string]models.StationID{"start": 0, "middle": 1, "end": 2},
			},
		},
		TrainTurns: make([]models.Turn, 8),
		Paths:      []models.Path{{0, 1, 1, 2}},
		TimedPaths: []models.TimedPath{{
			{Station: 0, Time: 0},
			{Station: 0, Time: 1},
			{Station: 0, Time: 2},
			{Station: 0, Time: 3},
			{Station: 0, Time: 4},
			{Station: 1, Time: 5},
			{Station: 1, Time: 6},
			{Station: 1, Time: 7},
			{Station: 2, Time: 8},
		}},
	}
	app.TrainTurns[4].MovingTrains = []string{"T1-middle"}
	app.TrainTurns[7].MovingTrains = []string{"T1-end"}

	wantTimes := []models.Time{4, 5, 7, 8}
	if got := app.tegEventTimes(); !reflect.DeepEqual(got, wantTimes) {
		t.Fatalf("event times = %v, want %v", got, wantTimes)
	}
	stations, _, edges, _, _ := app.formatGraphForOutput()
	wantStations := []uint16{
		0, 0, 4,
		8, 0, 8,
		5, 0, 5,
		5, 0, 7,
	}
	if !reflect.DeepEqual(stations, wantStations) {
		t.Fatalf("timed stations = %v, want active stations %v", stations, wantStations)
	}
	vertexCount := len(stations) / 3
	for _, vertexIndex := range edges {
		if int(vertexIndex) >= vertexCount {
			t.Fatalf("edge vertex %d exceeds vertex count %d", vertexIndex, vertexCount)
		}
	}
	wantEdges := []uint16{0, 2, 3, 1}
	if !reflect.DeepEqual(edges, wantEdges) {
		t.Fatalf("temporal edges = %v, want used movements %v", edges, wantEdges)
	}
	if startCount, endCount := app.endpointVertexCounts(); startCount != 1 || endCount != 1 {
		t.Fatalf("endpoint vertex counts = %d, %d; want 1, 1", startCount, endCount)
	}
}

func TestStationPathsFromTimedPreservesStepsForLayout(t *testing.T) {
	timedPaths := []models.TimedPath{{
		{Station: 0, Time: 0},
		{Station: 0, Time: 1},
		{Station: 1, Time: 5},
	}}

	got := stationPathsFromTimed(timedPaths)
	want := []models.Path{{0, 0, 1}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("station paths = %#v, want %#v", got, want)
	}
}

func TestAnimationTurnIndexesDoNotWrapAfterUint8(t *testing.T) {
	const turnIndex = 256

	app := Application{
		Cfg: Config{
			Start: "start",
			Graph: models.Graph{
				Stations:   []models.Station{{Name: "start"}},
				StationMap: map[string]models.StationID{"start": 0},
			},
		},
		TrainTurns: make([]models.Turn, turnIndex+1),
	}

	tests := []struct {
		name  string
		build func([]bool) []AnimationTurn
	}{
		{name: "normal", build: app.buildNormalTurns},
		{name: "TEG", build: app.buildTEGTurns},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			turns := tt.build([]bool{true})
			if got := turns[turnIndex].Turn; got != uint32(turnIndex) {
				t.Fatalf("turn %d encoded as %d", turnIndex, got)
			}
		})
	}
}

func TestBuildTEGTurnsUsesTimedPaths(t *testing.T) {
	app := Application{
		Cfg: Config{
			Graph: models.Graph{
				Stations: []models.Station{{Name: "start"}, {Name: "end"}},
				Edges:    []models.GraphEdge{{From: 0, To: 1, Cost: 1, Capacity: 1}},
			},
		},
		TrainTurns: make([]models.Turn, 5),
		TimedPaths: []models.TimedPath{{
			{Station: 0, Time: 0},
			{Station: 0, Time: 1},
			{Station: 0, Time: 2},
			{Station: 0, Time: 3},
			{Station: 0, Time: 4},
			{Station: 1, Time: 5},
		}},
	}

	got := app.buildTEGTurns([]bool{true, true})
	if len(got) != 5 {
		t.Fatalf("turn count = %d, want 5", len(got))
	}
	for turnIndex := range got {
		want := []AnimationMove{}
		if turnIndex == 4 {
			want = []AnimationMove{{Edge: 0, Direction: 0, Duration: 1}}
		}
		if !reflect.DeepEqual(got[turnIndex].Moves, want) {
			t.Fatalf("turn %d moves = %#v, want %#v", turnIndex, got[turnIndex].Moves, want)
		}
	}
}

func TestBuildTEGTurnsAnimatesStartWaits(t *testing.T) {
	app := Application{
		Cfg: Config{
			Start: "start",
			End:   "end",
			Mode:  "teg",
			Graph: models.Graph{
				Stations:   []models.Station{{Name: "start"}, {Name: "end"}},
				Edges:      []models.GraphEdge{{From: 0, To: 1, Cost: 1, Capacity: 1}},
				StationMap: map[string]models.StationID{"start": 0, "end": 1},
			},
		},
		TrainTurns: make([]models.Turn, 6),
		TimedPaths: []models.TimedPath{
			{{Station: 0, Time: 0}, {Station: 1, Time: 1}},
			{{Station: 0, Time: 0}, {Station: 0, Time: 1}, {Station: 0, Time: 2}, {Station: 0, Time: 3}, {Station: 0, Time: 4}, {Station: 0, Time: 5}, {Station: 1, Time: 6}},
		},
	}

	got := app.buildTEGTurns([]bool{true, true})
	for turnIndex := 0; turnIndex < 5; turnIndex++ {
		wantWait := AnimationMove{Edge: 2, Direction: 0, Elapsed: uint32(turnIndex), Duration: 5}
		if !slices.Contains(got[turnIndex].Moves, wantWait) {
			t.Fatalf("turn %d moves = %#v, want start wait %#v", turnIndex, got[turnIndex].Moves, wantWait)
		}
	}
}

func TestBuildNormalTurnsUsesUnitJourney(t *testing.T) {
	trainTurns := []models.Turn{
		{MovingTrains: []string{"T1-end"}},
		{MovingTrains: []string{"T2-end"}},
	}
	app := Application{
		Cfg: Config{
			Start: "start",
			Graph: models.Graph{
				Stations:   []models.Station{{Name: "start"}, {Name: "end"}},
				Edges:      []models.GraphEdge{{From: 0, To: 1, Cost: 1, Capacity: 1}},
				StationMap: map[string]models.StationID{"start": 0, "end": 1},
			},
		},
		TrainTurns: trainTurns,
	}

	got := app.buildNormalTurns([]bool{true, true})
	for turnIndex := range got {
		want := []AnimationMove{{
			Edge:      0,
			Direction: 0,
			Duration:  1,
		}}
		if !reflect.DeepEqual(got[turnIndex].Moves, want) {
			t.Fatalf("turn %d moves = %#v, want %#v", turnIndex, got[turnIndex].Moves, want)
		}
	}
}
