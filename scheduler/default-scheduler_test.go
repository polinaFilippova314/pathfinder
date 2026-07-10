package scheduler

import (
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
	graph: models.Graph{
		Stations: []models.Station{
			{},
			{Name: "waterloo"},
			{Name: "victoria"},
			{Name: "st_pancras"},
			{Name: "euston"},
		},
	},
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
	graph: models.Graph{
		Stations: []models.Station{
			{},
			{Name: "A"},
			{Name: "B"},
			{Name: "C"},
		},
	},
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
	graph: models.Graph{
		Stations: []models.Station{
			{},
			{Name: "A"},
			{Name: "B"},
			{Name: "C"},
			{Name: "D"},
		},
	},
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
	graph: models.Graph{
		Stations: []models.Station{
			{},
			{Name: "A"},
			{Name: "B"},
			{Name: "C"},
		},
	},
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
	graph: models.Graph{
		Stations: []models.Station{
			{},
			{Name: "A"},
			{Name: "B"},
			{Name: "C"},
		},
	},
}

type schedulerTestCase struct {
	name     string
	paths    []models.Path
	num      int
	graph    models.Graph
	expected []models.Turn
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
