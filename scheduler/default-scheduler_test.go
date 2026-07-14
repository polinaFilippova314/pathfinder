package scheduler

import (
	"fmt"
	"pathfinder/models"
	"slices"
	"testing"
)

var schedulerCase1 = struct {
	paths []models.Path
	num   int
	graph models.Graph
}{
	paths: []models.Path{
		{1, 2, 3}, // waterloo → victoria → st_pancras
		{1, 4, 3}, // waterloo → euston → st_pancras
	},
	num: 4,
	graph: schedulerTestGraph(
		[]models.Station{
			{},
			{Name: "waterloo"},
			{Name: "victoria"},
			{Name: "st_pancras"},
			{Name: "euston"},
		},
		[]models.Path{{1, 2, 3}, {1, 4, 3}},
		nil,
	),
}

var schedulerCase2 = struct {
	paths []models.Path
	num   int
	graph models.Graph
}{
	paths: []models.Path{
		{1, 2, 3},
	},
	num: 3,
	graph: schedulerTestGraph(
		[]models.Station{
			{},
			{Name: "A"},
			{Name: "B"},
			{Name: "C"},
		},
		[]models.Path{{1, 2, 3}}, nil),
}

// Case 3 — два пути разной длины, 3 поезда
var schedulerCase3 = struct {
	paths []models.Path
	num   int
	graph models.Graph
}{
	paths: []models.Path{
		{1, 2},       // A → B
		{1, 3, 4, 2}, // A → C → D → B
	},
	num: 3,
	graph: schedulerTestGraph(
		[]models.Station{
			{},
			{Name: "A"},
			{Name: "B"},
			{Name: "C"},
			{Name: "D"},
		},
		[]models.Path{{1, 2}, {1, 3, 4, 2}}, nil),
}

// Case 4 — один поезд, один путь
var schedulerCase4 = struct {
	paths []models.Path
	num   int
	graph models.Graph
}{
	paths: []models.Path{
		{1, 2, 3},
	},
	num: 1,
	graph: schedulerTestGraph(
		[]models.Station{
			{},
			{Name: "A"},
			{Name: "B"},
			{Name: "C"},
		},
		[]models.Path{{1, 2, 3}}, nil),
}

// Case 5 — много поездов, два коротких пути
var schedulerCase5 = struct {
	paths []models.Path
	num   int
	graph models.Graph
}{
	paths: []models.Path{
		{1, 2},
		{1, 3},
	},
	num: 10,
	graph: schedulerTestGraph(
		[]models.Station{
			{},
			{Name: "A"},
			{Name: "B"},
			{Name: "C"},
		},
		[]models.Path{{1, 2}, {1, 3}}, nil),
}

type schedulerTestCase struct {
	name     string
	paths    []models.Path
	num      int
	graph    models.Graph
	expected []models.Turn
}

func schedulerTestGraph(stations []models.Station, paths []models.Path, costs map[[2]models.StationID]models.Time) models.Graph {
	edges := []models.GraphEdge{}
	adjacency := make([][]models.GraphEdgeID, len(stations))
	edgesByPair := make(map[[2]models.StationID]models.GraphEdgeID)

	for _, path := range paths {
		for i := 1; i < len(path); i++ {
			from := path[i-1]
			to := path[i]
			key := [2]models.StationID{from, to}
			if from > to {
				key = [2]models.StationID{to, from}
			}

			if _, exists := edgesByPair[key]; exists {
				continue
			}

			cost := models.Time(1)
			if configuredCost, exists := costs[key]; exists {
				cost = configuredCost
			}

			edgeID := models.GraphEdgeID(len(edges))
			edgesByPair[key] = edgeID
			edges = append(edges, models.GraphEdge{
				From:     from,
				To:       to,
				Cost:     cost,
				Capacity: 1,
			})
			adjacency[from] = append(adjacency[from], edgeID)
			adjacency[to] = append(adjacency[to], edgeID)
		}
	}

	return models.Graph{
		Stations:  stations,
		Edges:     edges,
		Adjacency: adjacency,
	}
}

func TestScheduler(t *testing.T) {
	tests := []schedulerTestCase{
		{
			name:  "2 equal paths 4 trains",
			paths: schedulerCase1.paths,
			num:   schedulerCase1.num,
			graph: schedulerCase1.graph,
			expected: []models.Turn{
				{
					MovingTrains: []string{"T1-victoria", "T2-euston"},
				},
				{
					MovingTrains: []string{"T1-st_pancras", "T2-st_pancras", "T3-victoria", "T4-euston"},
				},
				{
					MovingTrains: []string{"T3-st_pancras", "T4-st_pancras"},
				},
			},
		},
		{
			name:  "1 path 3 trains",
			paths: schedulerCase2.paths,
			num:   schedulerCase2.num,
			graph: schedulerCase2.graph,
			expected: []models.Turn{
				{MovingTrains: []string{"T1-B"}},
				{MovingTrains: []string{"T1-C", "T2-B"}},
				{MovingTrains: []string{"T2-C", "T3-B"}},
				{MovingTrains: []string{"T3-C"}},
			},
		},
		{
			name:  "2 diff paths 3 trains",
			paths: schedulerCase3.paths,
			num:   schedulerCase3.num,
			graph: schedulerCase3.graph,
			expected: []models.Turn{
				{MovingTrains: []string{"T1-B", "T2-C"}},
				{MovingTrains: []string{"T2-D", "T3-B"}},
				{MovingTrains: []string{"T2-B"}},
			},
		},
		{
			name:  "1 path 1 train",
			paths: schedulerCase4.paths,
			num:   schedulerCase4.num,
			graph: schedulerCase4.graph,
			expected: []models.Turn{
				{MovingTrains: []string{"T1-B"}},
				{MovingTrains: []string{"T1-C"}},
			},
		},
		{
			name:  "2 short paths 10 trains",
			paths: schedulerCase5.paths,
			num:   schedulerCase5.num,
			graph: schedulerCase5.graph,
			expected: []models.Turn{
				{MovingTrains: []string{"T1-B", "T2-C"}},
				{MovingTrains: []string{"T3-B", "T4-C"}},
				{MovingTrains: []string{"T5-B", "T6-C"}},
				{MovingTrains: []string{"T7-B", "T8-C"}},
				{MovingTrains: []string{"T9-B", "T10-C"}},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, _ := DefaultScheduler(tt.paths, tt.num, tt.graph)
			if len(got) != len(tt.expected) {
				t.Fatalf("got %d turns, want %d", len(got), len(tt.expected))
			}
			for i := range got {
				if !slices.Equal(got[i].MovingTrains, tt.expected[i].MovingTrains) {
					t.Errorf(
						"turn %d: got %v, want %v",
						i,
						got[i].MovingTrains,
						tt.expected[i].MovingTrains,
					)
				}
			}
		})
	}
}

func TestDefaultSchedulerUsesWeightedEdgeCosts(t *testing.T) {
	paths := []models.Path{{1, 2, 3}}
	graph := schedulerTestGraph(
		[]models.Station{
			{},
			{Name: "A"},
			{Name: "B"},
			{Name: "C"},
		},
		paths,
		map[[2]models.StationID]models.Time{
			[2]models.StationID{1, 2}: 3,
			[2]models.StationID{2, 3}: 2,
		},
	)

	got, err := DefaultScheduler(paths, 1, graph)
	if err != nil {
		t.Fatalf("DefaultScheduler() error = %v", err)
	}

	want := []models.Turn{
		{},
		{},
		{MovingTrains: []string{"T1-B"}},
		{},
		{MovingTrains: []string{"T1-C"}},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d turns, want %d", len(got), len(want))
	}
	for i := range got {
		if !slices.Equal(got[i].MovingTrains, want[i].MovingTrains) {
			t.Errorf("turn %d: got %v, want %v", i, got[i].MovingTrains, want[i].MovingTrains)
		}
	}
}

func TestCalcWeightedLengthsReturnsTotalsAndLegCosts(t *testing.T) {
	paths := []models.Path{{1, 2, 3}}
	graph := schedulerTestGraph(
		[]models.Station{{}, {}, {}, {}},
		paths,
		map[[2]models.StationID]models.Time{
			[2]models.StationID{1, 2}: 3,
			[2]models.StationID{2, 3}: 2,
		},
	)

	totals, legCosts := CalcWeightedLengths(paths, graph)
	if !slices.Equal(totals, []int{5}) {
		t.Fatalf("totals = %v, want [5]", totals)
	}
	if len(legCosts) != 1 || !slices.Equal(legCosts[0], []int{3, 2}) {
		t.Fatalf("legCosts = %v, want [[3 2]]", legCosts)
	}
}

func TestTEGTurnsPrint(t *testing.T) {
	const (
		bondSquare     models.StationID  = 0
		spacePort      models.StationID  = 1
		appleAvenue    models.StationID  = 2
		orangeJunction models.StationID  = 3
		trainCount     models.TrainCount = 4
		expectedTurns                    = 6
	)

	paths := []models.Path{
		{bondSquare, appleAvenue, orangeJunction, spacePort},
		{bondSquare, bondSquare, appleAvenue, orangeJunction, spacePort},
		{bondSquare, bondSquare, bondSquare, appleAvenue, orangeJunction, spacePort},
		{bondSquare, bondSquare, bondSquare, bondSquare, appleAvenue, orangeJunction, spacePort},
	}
	graph := models.Graph{
		Stations: []models.Station{
			{Name: "bond_square", X: 20, Y: 6},
			{Name: "space_port", X: 1, Y: 11},
			{Name: "apple_avenue", X: 7, Y: 7},
			{Name: "orange_junction", X: 6, Y: 1},
		},
	}
	want := []models.Turn{
		{MovingTrains: []string{"T1-apple_avenue"}},
		{MovingTrains: []string{"T1-orange_junction", "T2-apple_avenue"}},
		{MovingTrains: []string{"T1-space_port", "T2-orange_junction", "T3-apple_avenue"}},
		{MovingTrains: []string{"T2-space_port", "T3-orange_junction", "T4-apple_avenue"}},
		{MovingTrains: []string{"T3-space_port", "T4-orange_junction"}},
		{MovingTrains: []string{"T4-space_port"}},
	}

	if len(paths) != int(trainCount) {
		t.Fatalf("got %d train paths, want %d", len(paths), trainCount)
	}
	if len(want) != expectedTurns {
		t.Fatalf("test setup has %d expected turns, want %d", len(want), expectedTurns)
	}

	turns, err := TEGTurns(paths, graph)
	if err != nil {
		t.Fatalf("TEGTurns() error = %v", err)
	}

	fmt.Printf("TEGTurns slice for data/1_test.txt: %#v\n", turns)
	for turnIndex, turn := range turns {
		fmt.Printf("turn %d: %v\n", turnIndex+1, turn.MovingTrains)
	}

	if len(turns) != len(want) {
		t.Fatalf("got %d turns, want %d", len(turns), len(want))
	}
	for turnIndex := range turns {
		if !slices.Equal(turns[turnIndex].MovingTrains, want[turnIndex].MovingTrains) {
			t.Errorf(
				"turn %d: got %v, want %v",
				turnIndex+1,
				turns[turnIndex].MovingTrains,
				want[turnIndex].MovingTrains,
			)
		}
	}
}
