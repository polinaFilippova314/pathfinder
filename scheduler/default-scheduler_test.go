package scheduler

import (
	"pathfinder/models"
	"testing"
)

type schedulerTestCase struct {
	name      string
	paths     []models.Path
	num       int
	graph     models.Graph
	wantTurns int
}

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

func TestScheduler(t *testing.T) {
	tests := []schedulerTestCase{
		{name: "2 equlal paths 4 trains",
			paths:     schedulerCase1.paths,
			num:       schedulerCase1.num,
			graph:     schedulerCase1.graph,
			wantTurns: 3},
		{name: "1 path 3 trains",
			paths:     schedulerCase2.paths,
			num:       schedulerCase2.num,
			graph:     schedulerCase2.graph,
			wantTurns: 5},
		{name: "2 diff paths 3 trains",
			paths:     schedulerCase3.paths,
			num:       schedulerCase3.num,
			graph:     schedulerCase3.graph,
			wantTurns: 3},
		{name: "1 path 1 train",
			paths:     schedulerCase4.paths,
			num:       schedulerCase4.num,
			graph:     schedulerCase4.graph,
			wantTurns: 2},
		{name: "2 short paths 10 trains",
			paths:     schedulerCase5.paths,
			num:       schedulerCase5.num,
			graph:     schedulerCase5.graph,
			wantTurns: 6},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

		})
	}
}
