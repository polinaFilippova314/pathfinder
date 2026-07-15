package pathfinder

import (
	"fmt"
	"pathfinder/models"
	"testing"
)

var case1 = models.Graph{
	Stations: []models.Station{
		{},
		{Name: "1"},
		{Name: "2"},
		{Name: "3"},
		{Name: "4"},
	},
	StationMap: map[string]models.StationID{"1": 1, "2": 2, "3": 3, "4": 4},
	ConnectionMap: map[models.StationID][]models.StationID{
		1: {2},
		2: {3},
		3: {4},
	},
}

var case2 = models.Graph{
	Stations: []models.Station{
		{},
		{Name: "1"},
		{Name: "2"},
	},
	StationMap: map[string]models.StationID{"1": 1, "2": 2},
	ConnectionMap: map[models.StationID][]models.StationID{
		1: {2},
	},
}

var case3 = models.Graph{
	Stations: []models.Station{
		{},
		{Name: "1"},
		{Name: "2"},
		{Name: "3"},
		{Name: "4"},
	},
	StationMap: map[string]models.StationID{"1": 1, "2": 2, "3": 3, "4": 4},
	ConnectionMap: map[models.StationID][]models.StationID{
		1: {2, 3},
		2: {4},
		3: {4},
	},
}

var case4 = models.Graph{
	Stations: []models.Station{
		{},
		{Name: "1"},
		{Name: "2"},
		{Name: "3"},
		{Name: "4"},
	},
	StationMap: map[string]models.StationID{"1": 1, "2": 2, "3": 3, "4": 4},
	ConnectionMap: map[models.StationID][]models.StationID{
		1: {2},
		3: {4},
	},
}

var case5 = models.Graph{
	Stations: []models.Station{
		{},
		{Name: "1"},
		{Name: "2"},
		{Name: "3"},
		{Name: "4"},
	},
	StationMap: map[string]models.StationID{"1": 1, "2": 2, "3": 3, "4": 4},
	ConnectionMap: map[models.StationID][]models.StationID{
		1: {2, 4},
		2: {3},
		3: {1},
	},
}
var case6 = models.Graph{
	Stations: []models.Station{
		{},
		{Name: "1"},
		{Name: "2"},
		{Name: "3"},
		{Name: "4"},
	},
	StationMap: map[string]models.StationID{"1": 1, "2": 2, "3": 3, "4": 4},
	ConnectionMap: map[models.StationID][]models.StationID{
		1: {2, 3},
		3: {2},
	},
}

func TestBFS(t *testing.T) {
	tests := []struct {
		name     string
		start    string
		end      string
		graph    models.Graph
		expected models.Path
		wantErr  bool
	}{
		{
			name:     "simple chain",
			start:    "1",
			end:      "4",
			graph:    case1,
			expected: models.Path{1, 2, 3, 4},
			wantErr:  false,
		},
		{
			name:     "direct connection",
			start:    "1",
			end:      "2",
			graph:    case2,
			expected: models.Path{1, 2},
			wantErr:  false,
		},
		{
			name:     "multiple paths",
			start:    "1",
			end:      "4",
			graph:    case3,
			expected: models.Path{1, 2, 4},
			wantErr:  false,
		},
		{
			name:     "no path",
			start:    "1",
			end:      "4",
			graph:    case4,
			expected: nil,
			wantErr:  true,
		},
		{
			name:     "cycle in graph",
			start:    "1",
			end:      "4",
			graph:    case5,
			expected: models.Path{1, 4},
			wantErr:  false,
		},
		{
			name:     "cycle with start-end",
			start:    "1",
			end:      "2",
			graph:    case6,
			expected: models.Path{1, 2},
			wantErr:  false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			usedEdges := make(map[[2]models.StationID]bool)
			visitedLocal := make([]bool, len(tt.graph.Stations))
			cameFrom := make([]models.StationID, len(tt.graph.Stations))
			got, err := defaultBFS(tt.start, tt.end, tt.graph, usedEdges, visitedLocal, cameFrom, BuildBFSEdges(tt.graph))
			if tt.wantErr && err == nil {
				t.Errorf("expected error but got nil")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("No expected error")
			}
			if !tt.wantErr {
				if len(got) == len(tt.expected) {
					for i, _ := range got {
						if got[i] != tt.expected[i] {
							t.Errorf("expected %v and got: %v", tt.expected, got)
						}
					}
				} else {
					t.Errorf("expected %v and got: %v", tt.expected, got)
				}
			}

		})
	}
}
func TestFind(t *testing.T) {
	tests := []struct {
		name        string
		start       string
		end         string
		graph       models.Graph
		expectedLen int
		wantErr     bool
	}{
		{
			name:        "single path",
			start:       "1",
			end:         "4",
			graph:       case1,
			expectedLen: 1,
			wantErr:     false,
		},
		{
			name:        "direct connection",
			start:       "1",
			end:         "2",
			graph:       case2,
			expectedLen: 1,
			wantErr:     false,
		},
		{
			name:        "two disjoint paths",
			start:       "1",
			end:         "4",
			graph:       case3,
			expectedLen: 2,
			wantErr:     false,
		},
		{
			name:        "no path",
			start:       "1",
			end:         "4",
			graph:       case4,
			expectedLen: 0,
			wantErr:     true,
		},
		{
			name:        "direct edge and longer path",
			start:       "1",
			end:         "2",
			graph:       case6,
			expectedLen: 2,
			wantErr:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, got, err := FindAllPath(tt.start, tt.end, tt.graph, tt.graph.ConnectionMap)
			if tt.wantErr && err == nil {
				t.Errorf("expected error but got nil")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
			if !tt.wantErr && len(got) != tt.expectedLen {
				t.Errorf("expected %d paths, got %d: %v", tt.expectedLen, len(got), got)
			}
		})
	}
}

func BenchmarkFind(b *testing.B) {
	for i := 0; i < b.N; i++ {
		FindAllPath("1", "4", case3, case3.ConnectionMap)
	}
}
func generateLargeGraph(size int) models.Graph {
	stations := make([]models.Station, size+1)
	stationMap := make(map[string]models.StationID, size)
	connectionMap := make(map[models.StationID][]models.StationID, size)

	for i := 1; i <= size; i++ {
		stations[i] = models.Station{Name: fmt.Sprintf("%d", i)}
		stationMap[fmt.Sprintf("%d", i)] = models.StationID(i)
		if i < size {
			connectionMap[models.StationID(i)] = []models.StationID{models.StationID(i + 1)}
		}
	}
	return models.Graph{
		Stations:      stations,
		StationMap:    stationMap,
		ConnectionMap: connectionMap,
	}
}
func BenchmarkFindLarge(b *testing.B) {
	g := generateLargeGraph(10000)
	for i := 0; i < b.N; i++ {
		FindAllPath("1", "10000", g, g.ConnectionMap)
	}
}
