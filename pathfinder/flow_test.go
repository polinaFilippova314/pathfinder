package pathfinder

import (
	"container/heap"
	"reflect"
	"strings"
	"testing"

	"pathfinder/models"
)

func TestFindNextReturnsOtherEndpoint(t *testing.T) {
	edge := models.GraphEdge{From: 1, To: 2}

	got, err := findNext(edge, 1)
	if err != nil {
		t.Fatalf("findNext() error = %v, want nil", err)
	}
	if got != 2 {
		t.Fatalf("findNext() = %d, want 2", got)
	}

	got, err = findNext(edge, 2)
	if err != nil {
		t.Fatalf("findNext() error = %v, want nil", err)
	}
	if got != 1 {
		t.Fatalf("findNext() = %d, want 1", got)
	}
}

func TestFindNextRejectsUnrelatedStation(t *testing.T) {
	_, err := findNext(models.GraphEdge{From: 1, To: 2}, 3)
	if err == nil {
		t.Fatal("findNext() error = nil, want error")
	}
}

func TestNewDinicInitializesGraphState(t *testing.T) {
	d := NewDinic(3)
	if len(d.Graph) != 3 || len(d.Level) != 3 || len(d.Work) != 3 {
		t.Fatalf("NewDinic() lengths = graph:%d level:%d work:%d; want 3 each", len(d.Graph), len(d.Level), len(d.Work))
	}
}

func TestDinicAddEdgeAddsForwardAndReverseEdges(t *testing.T) {
	d := NewDinic(2)
	d.AddEdge(0, 1, 5, 7, 2, models.TypeMove)

	if len(d.Graph[0]) != 1 || len(d.Graph[1]) != 1 {
		t.Fatalf("edge counts = %d, %d; want 1, 1", len(d.Graph[0]), len(d.Graph[1]))
	}

	forward := d.Graph[0][0]
	reverse := d.Graph[1][0]
	if forward.To != 1 || forward.ReverseIndex != 0 || forward.Capacity != 2 || forward.OriginalCap != 2 || forward.Cost != 5 || forward.InfoID != 7 || forward.Type != models.TypeMove {
		t.Fatalf("forward edge = %#v, want populated edge to 1", forward)
	}
	if reverse.To != 0 || reverse.ReverseIndex != 0 || reverse.Capacity != 0 || reverse.Cost != -5 {
		t.Fatalf("reverse edge = %#v, want zero-capacity reverse edge to 0", reverse)
	}

	d.AddEdge(0, 1, 1, 0, 0, models.TypeMove)
	if len(d.Graph[0]) != 1 || len(d.Graph[1]) != 1 {
		t.Fatalf("zero-capacity AddEdge changed edge counts to %d, %d", len(d.Graph[0]), len(d.Graph[1]))
	}
}

func TestDinicBuildLevelsIgnoresSaturatedEdges(t *testing.T) {
	d := NewDinic(3)
	d.AddEdge(0, 1, 0, 0, 1, models.TypeMove)
	d.AddEdge(1, 2, 0, 0, 1, models.TypeMove)
	d.Graph[0][0].Capacity = 0

	if d.buildLevels(0, 2) {
		t.Fatal("buildLevels() = true, want false when the only outgoing edge is saturated")
	}
	if d.Level[0] != 0 || d.Level[1] != -1 || d.Level[2] != -1 {
		t.Fatalf("levels = %#v, want [0 -1 -1]", d.Level)
	}
}

func TestDinicPushFlowSendsBottleneckCapacity(t *testing.T) {
	d := NewDinic(3)
	d.AddEdge(0, 1, 0, 0, 2, models.TypeMove)
	d.AddEdge(1, 2, 0, 0, 1, models.TypeMove)

	if !d.buildLevels(0, 2) {
		t.Fatal("buildLevels() = false, want true")
	}

	sent := d.pushFlow(0, 2, models.InfiniteCapacity)
	if sent != 1 {
		t.Fatalf("pushFlow() = %d, want 1", sent)
	}
	if d.Graph[0][0].Capacity != 1 || d.Graph[1][1].Capacity != 0 {
		t.Fatalf("forward capacities = %d, %d; want 1, 0", d.Graph[0][0].Capacity, d.Graph[1][1].Capacity)
	}
	if d.Graph[1][0].Capacity != 1 || d.Graph[2][0].Capacity != 1 {
		t.Fatalf("reverse capacities = %d, %d; want 1, 1", d.Graph[1][0].Capacity, d.Graph[2][0].Capacity)
	}
}

func TestDinicMaxFlowFindsTwoDisjointPaths(t *testing.T) {
	d := NewDinic(4)
	d.AddEdge(0, 1, 0, 0, 1, models.TypeMove)
	d.AddEdge(1, 3, 0, 0, 1, models.TypeMove)
	d.AddEdge(0, 2, 0, 0, 1, models.TypeMove)
	d.AddEdge(2, 3, 0, 0, 1, models.TypeMove)

	got := d.MaxFlow(0, 3)
	if got != 2 || d.Max != 2 {
		t.Fatalf("MaxFlow() = %d and Max = %d, want 2 and 2", got, d.Max)
	}
}

func TestDinicExtractPathsReturnsUsedStationPaths(t *testing.T) {
	g := linearFlowGraph()
	d := BuildDinicNetwork(g, 0, 2, 1)
	flow := d.MaxFlow(d.Source, d.Sink)

	paths, err := extractUsedPaths(d.Graph, d.Source, d.Sink, flow, 0, models.ExtractRegular)
	if err != nil {
		t.Fatalf("extractUsedPaths() error = %v, want nil", err)
	}

	wantPaths := []models.Path{{0, 1, 2}}
	if !reflect.DeepEqual(paths, wantPaths) {
		t.Fatalf("paths = %#v, want %#v", paths, wantPaths)
	}
	longest, lengths := parsePaths(paths)
	if longest != 3 || !reflect.DeepEqual(lengths, []int{3}) {
		t.Fatalf("longest, lengths = %d, %#v; want 3, []int{3}", longest, lengths)
	}
}

func TestDinicExtractPathsErrorsWhenFlowEdgesAreMissing(t *testing.T) {
	d := NewDinic(2)
	_, err := extractUsedPaths(d.Graph, 0, 1, 1, 0, models.ExtractRegular)
	if err == nil {
		t.Fatal("extractUsedPaths() error = nil, want error")
	}
}

func TestBuildDinicNetworkUsesSplitNodesAndCapacities(t *testing.T) {
	g := linearFlowGraph()
	d := BuildDinicNetwork(g, 0, 2, 4)

	if d.Source != 6 || d.Sink != 7 || len(d.Graph) != 8 {
		t.Fatalf("source, sink, nodes = %d, %d, %d; want 6, 7, 8", d.Source, d.Sink, len(d.Graph))
	}
	if got := d.Graph[d.Source][0]; got.To != inNode(0) || got.Capacity != models.InfiniteCapacity || got.Type != models.TypeStart {
		t.Fatalf("source edge = %#v, want unit-capacity edge to start in-node", got)
	}
	if !hasFlowEdge(d.Graph[outNode(2)], d.Sink, models.InfiniteCapacity, models.TypeEnd) {
		t.Fatalf("end out-node edges = %#v, want unit-capacity edge to sink", d.Graph[outNode(2)])
	}
	if !hasFlowEdge(d.Graph[inNode(1)], outNode(1), 1, models.TypeInternal) {
		t.Fatalf("middle station internal edges = %#v, want capacity 1", d.Graph[inNode(1)])
	}
	if !hasFlowEdge(d.Graph[outNode(0)], inNode(1), 1, models.TypeMove) {
		t.Fatalf("start move edges = %#v, want edge to middle in-node", d.Graph[outNode(0)])
	}
}

func TestSplitNodeIDs(t *testing.T) {
	if inNode(3) != 6 || outNode(3) != 7 {
		t.Fatalf("inNode/outNode for 3 = %d/%d, want 6/7", inNode(3), outNode(3))
	}
}

func TestNewMinCostMaxFlowInitializesGraphState(t *testing.T) {
	m := newMinCostMaxFlow(3)
	if len(m.Graph) != 3 || len(m.Distance) != 3 || len(m.PrevStation) != 3 || len(m.PrevEdge) != 3 || len(m.Potential) != 3 {
		t.Fatalf("newMinCostMaxFlow() did not initialize all slices to length 3")
	}
}

func TestMinCostMaxFlowAddEdgeAddsForwardAndReverseEdges(t *testing.T) {
	m := newMinCostMaxFlow(2)
	m.AddEdge(0, 1, 4, 9, 3, models.TypeMove)

	forward := m.Graph[0][0]
	reverse := m.Graph[1][0]
	if forward.To != 1 || forward.ReverseIndex != 0 || forward.Capacity != 3 || forward.OriginalCap != 3 || forward.Cost != 4 || forward.InfoID != 9 || forward.Type != models.TypeMove {
		t.Fatalf("forward edge = %#v, want populated edge to 1", forward)
	}
	if reverse.To != 0 || reverse.ReverseIndex != 0 || reverse.Capacity != 0 || reverse.Cost != -4 {
		t.Fatalf("reverse edge = %#v, want zero-capacity reverse edge to 0", reverse)
	}

	m.AddEdge(0, 1, 1, 0, 0, models.TypeMove)
	if len(m.Graph[0]) != 1 || len(m.Graph[1]) != 1 {
		t.Fatalf("zero-capacity AddEdge changed edge counts to %d, %d", len(m.Graph[0]), len(m.Graph[1]))
	}
}

func TestMinCostMaxFlowDijkstraFindsCheapestResidualPath(t *testing.T) {
	m := newMinCostMaxFlow(4)
	m.AddEdge(0, 1, 5, 0, 1, models.TypeMove)
	m.AddEdge(0, 2, 1, 0, 1, models.TypeMove)
	m.AddEdge(2, 1, 1, 0, 1, models.TypeMove)
	m.AddEdge(1, 3, 1, 0, 1, models.TypeMove)

	if !m.Dijkstra(0, 3) {
		t.Fatal("Dijkstra() = false, want true")
	}
	if m.Distance[3] != 3 {
		t.Fatalf("Distance[sink] = %d, want 3", m.Distance[3])
	}
	if m.PrevStation[3] != 1 || m.PrevStation[1] != 2 {
		t.Fatalf("PrevStation = %#v, want sink reached through 1 and 1 through 2", m.PrevStation)
	}
	if m.Potential[3] != 3 {
		t.Fatalf("Potential[sink] = %d, want 3", m.Potential[3])
	}

	missing := newMinCostMaxFlow(2)
	if missing.Dijkstra(0, 1) {
		t.Fatal("Dijkstra() = true, want false when sink is unreachable")
	}
}

func TestMinCostMaxFlowRunFlowSendsAvailableFlow(t *testing.T) {
	m := newMinCostMaxFlow(4)
	m.Source = 0
	m.Sink = 3
	m.AddEdge(0, 1, 1, 0, 2, models.TypeMove)
	m.AddEdge(1, 3, 1, 0, 1, models.TypeMove)
	m.AddEdge(0, 2, 1, 0, 1, models.TypeMove)
	m.AddEdge(2, 3, 1, 0, 1, models.TypeMove)

	got := m.RunFlow(3)
	if got != 2 {
		t.Fatalf("RunFlow() = %d, want 2", got)
	}
}

func TestInitMinCostMaxFlowUsesSplitNodesAndCapacities(t *testing.T) {
	m := initMinCostMaxFlow(linearFlowGraph(), 0, 2, 4)

	if m.Source != 6 || m.Sink != 7 || len(m.Graph) != 8 {
		t.Fatalf("source, sink, nodes = %d, %d, %d; want 6, 7, 8", m.Source, m.Sink, len(m.Graph))
	}
	if got := m.Graph[m.Source][0]; got.To != inNode(0) || got.Capacity != 4 || got.Type != models.TypeStart {
		t.Fatalf("source edge = %#v, want unit-capacity edge to start in-node", got)
	}
}

func TestMinCostMaxFlowExtractsUsedStationPaths(t *testing.T) {
	m := initMinCostMaxFlow(linearFlowGraph(), 0, 2, 1)
	flow := m.RunFlow(1)

	paths, err := extractUsedPaths(m.Graph, m.Source, m.Sink, flow, 0, models.ExtractRegular)
	if err != nil {
		t.Fatalf("extractUsedPaths() error = %v, want nil", err)
	}

	wantPaths := []models.Path{{0, 1, 2}}
	if !reflect.DeepEqual(paths, wantPaths) {
		t.Fatalf("paths = %#v, want %#v", paths, wantPaths)
	}
	longest, lengths := parsePaths(paths)
	if longest != 3 || !reflect.DeepEqual(lengths, []int{3}) {
		t.Fatalf("longest, lengths = %d, %#v; want 3, []int{3}", longest, lengths)
	}
}

func TestFindMinCostMaxFlowPathsReturnsBestSinglePath(t *testing.T) {
	_, paths, err := FindMinCostMaxFlowPaths(linearFlowGraph(), "a", "c", 1)
	if err != nil {
		t.Fatalf("FindMinCostMaxFlowPaths() error = %v, want nil", err)
	}

	wantPaths := []models.Path{{0, 1, 2}}
	if !reflect.DeepEqual(paths, wantPaths) {
		t.Fatalf("paths = %#v, want %#v", paths, wantPaths)
	}
}

func TestPriorityQueueOrdersByDistance(t *testing.T) {
	pq := PriorityQueue{}
	heap.Init(&pq)
	heap.Push(&pq, &QueueNode{ID: 2, Distance: 20})
	heap.Push(&pq, &QueueNode{ID: 1, Distance: 10})

	if pq.Len() != 2 || pq[0].Index != 0 || pq[1].Index != 1 {
		t.Fatalf("priority queue state = %#v, want two indexed nodes", pq)
	}

	first := heap.Pop(&pq).(*QueueNode)
	second := heap.Pop(&pq).(*QueueNode)
	if first.ID != 1 || second.ID != 2 {
		t.Fatalf("pop order = %d, %d; want 1, 2", first.ID, second.ID)
	}
	if first.Index != -1 || second.Index != -1 {
		t.Fatalf("popped indexes = %d, %d; want -1, -1", first.Index, second.Index)
	}
}

func TestCalculateHorizonUsesCeilingBatchesPlusDistance(t *testing.T) {
	tests := []struct {
		name     string
		maxFlow  int
		trains   models.TrainCount
		distance uint32
		want     int
	}{
		{name: "partial final batch", maxFlow: 2, trains: 5, distance: 3, want: 5},
		{name: "even batches", maxFlow: 3, trains: 6, distance: 1, want: 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := calculateHorizon(models.TrainCount(tt.maxFlow), tt.trains, int(tt.distance))
			if got != tt.want {
				t.Fatalf("calculateHorizon() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestBuildTimeExpandedGraphUsesExpectedLayers(t *testing.T) {
	d := buildTimeExpandedGraph(linearFlowGraph(), 0, 2, 2, 2)

	if d.LayerSize != 6 || d.Source != 18 || d.Sink != 19 || len(d.Graph) != 20 {
		t.Fatalf("layerSize, source, sink, nodes = %d, %d, %d, %d; want 6, 18, 19, 20", d.LayerSize, d.Source, d.Sink, len(d.Graph))
	}
	if got := d.Graph[d.Source][0]; got.To != inTimeExpandedNode(0, 0, d.LayerSize) || got.Capacity != 2 || got.Type != models.TypeStart {
		t.Fatalf("source edge = %#v, want train edge to start at t=0", got)
	}
}

func TestTimeExpandedNodeEncodingRoundTrips(t *testing.T) {
	layerSize := models.FlowNodeID(6)
	in := inTimeExpandedNode(2, 3, layerSize)
	out := outTimeExpandedNode(2, 3, layerSize)
	if in != 22 || out != 23 {
		t.Fatalf("in/out time-expanded node = %d/%d, want 22/23", in, out)
	}

	d := &Dinic{LayerSize: layerSize}
	station, time, side := decodeTEGNode(out, d.LayerSize)
	if station != 2 || time != 3 || side != 1 {
		t.Fatalf("decodeTEGNode() = %d, %d, %d; want 2, 3, 1", station, time, side)
	}
}

func TestExtractUsedTimedPathsPreservesTimeLayers(t *testing.T) {
	const (
		start   models.StationID = 0
		middle  models.StationID = 1
		end     models.StationID = 2
		horizon models.Time      = 5
	)
	layerSize := models.FlowNodeID(6)
	source := models.FlowNodeID(horizon+1) * layerSize
	sink := source + 1

	type transition struct {
		fromStation models.StationID
		fromTime    models.Time
		toStation   models.StationID
		toTime      models.Time
		edgeType    models.EdgeType
	}

	tests := []struct {
		name        string
		transitions []transition
		want        models.TimedPath
	}{
		{
			name: "cost-1 movement",
			transitions: []transition{
				{fromStation: start, fromTime: 0, toStation: end, toTime: 1, edgeType: models.TypeMove},
			},
			want: models.TimedPath{{Station: start, Time: 0}, {Station: end, Time: 1}},
		},
		{
			name: "cost-5 movement",
			transitions: []transition{
				{fromStation: start, fromTime: 0, toStation: end, toTime: 5, edgeType: models.TypeMove},
			},
			want: models.TimedPath{{Station: start, Time: 0}, {Station: end, Time: 5}},
		},
		{
			name: "start wait",
			transitions: []transition{
				{fromStation: start, fromTime: 0, toStation: start, toTime: 1, edgeType: models.TypeWait},
				{fromStation: start, fromTime: 1, toStation: end, toTime: 2, edgeType: models.TypeMove},
			},
			want: models.TimedPath{{Station: start, Time: 0}, {Station: start, Time: 1}, {Station: end, Time: 2}},
		},
		{
			name: "intermediate wait",
			transitions: []transition{
				{fromStation: start, fromTime: 0, toStation: middle, toTime: 1, edgeType: models.TypeMove},
				{fromStation: middle, fromTime: 1, toStation: middle, toTime: 2, edgeType: models.TypeWait},
				{fromStation: middle, fromTime: 2, toStation: end, toTime: 3, edgeType: models.TypeMove},
			},
			want: models.TimedPath{{Station: start, Time: 0}, {Station: middle, Time: 1}, {Station: middle, Time: 2}, {Station: end, Time: 3}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := NewDinic(int(sink + 1))
			startNode := inTimeExpandedNode(start, 0, layerSize)
			d.AddEdge(source, startNode, 0, 0, 1, models.TypeStart)

			for _, tr := range tt.transitions {
				from := inTimeExpandedNode(tr.fromStation, tr.fromTime, layerSize)
				to := inTimeExpandedNode(tr.toStation, tr.toTime, layerSize)
				d.AddEdge(from, to, models.Cost(tr.toTime-tr.fromTime), 0, 1, tr.edgeType)
			}

			last := tt.transitions[len(tt.transitions)-1]
			endNode := inTimeExpandedNode(last.toStation, last.toTime, layerSize)
			d.AddEdge(endNode, sink, 0, 0, 1, models.TypeEnd)

			if flow := d.MaxFlow(source, sink); flow != 1 {
				t.Fatalf("MaxFlow() = %d, want 1", flow)
			}
			got, err := extractUsedTimedPaths(d.Graph, source, sink, 1, layerSize)
			if err != nil {
				t.Fatalf("extractUsedTimedPaths() error = %v", err)
			}

			want := []models.TimedPath{tt.want}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("timed paths = %#v, want %#v", got, want)
			}
		})
	}
}

func TestCanFinishWithinHorizonChecksEnoughTimeForAllTrains(t *testing.T) {
	g := linearFlowGraph()

	if ok, _ := canFinishWithinHorizon(g, 0, 2, 1, 1); ok {
		t.Fatal("canFinishWithinHorizon() = true at horizon 1, want false")
	}
	if ok, _ := canFinishWithinHorizon(g, 0, 2, 1, 2); !ok {
		t.Fatal("canFinishWithinHorizon() = false at horizon 2, want true")
	}
}

func TestSolveTimeExpandedGraphFindsMinimumAndExtractsPath(t *testing.T) {
	_, minTime, paths, err := SolveTimeExpandedGraph(linearFlowGraph(), "a", "c", 1)
	if err != nil {
		t.Fatalf("SolveTimeExpandedGraph() error = %v, want nil", err)
	}

	wantPaths := []models.TimedPath{{
		{Station: 0, Time: 0},
		{Station: 1, Time: 1},
		{Station: 2, Time: 2},
	}}
	if minTime != 2 || !reflect.DeepEqual(paths, wantPaths) {
		t.Fatalf("minTime, paths = %d, %#v; want 2, %#v", minTime, paths, wantPaths)
	}
}

func TestExtractTimeExpandedPathsErrorsWhenFlowEdgesAreMissing(t *testing.T) {
	d := &Dinic{
		Graph:     make([][]models.FlowEdge, 2),
		Source:    0,
		Sink:      1,
		LayerSize: 2,
		Max:       1,
	}

	_, err := extractUsedPaths(d.Graph, d.Source, d.Sink, 1, d.LayerSize, models.ExtractTEG)
	if err == nil {
		t.Fatal("extractUsedPaths() error = nil, want error")
	}
}

func TestFindPathsReturnsErrorWhenNoFlowExists(t *testing.T) {
	g := models.Graph{
		Stations: []models.Station{
			{Name: "a", Capacity: models.InfiniteCapacity},
			{Name: "b", Capacity: models.InfiniteCapacity},
		},
		StationMap:        map[string]models.StationID{"a": 0, "b": 1},
		DistanceFromStart: []uint32{0, ^uint32(0)},
	}

	_, err := FindPaths("a", "b", g, 1)
	if err == nil || !strings.Contains(err.Error(), "No flow found") {
		t.Fatalf("FindPaths() error = %v, want no-flow error", err)
	}
}

func linearFlowGraph() models.Graph {
	return models.Graph{
		Stations: []models.Station{
			{Name: "a", Capacity: models.InfiniteCapacity},
			{Name: "b", Capacity: 1},
			{Name: "c", Capacity: models.InfiniteCapacity},
		},
		Edges: []models.GraphEdge{
			{From: 0, To: 1, Cost: 1, Capacity: 1},
			{From: 1, To: 2, Cost: 1, Capacity: 1},
		},
		Adjacency: [][]models.GraphEdgeID{{0}, {0, 1}, {1}},
		StationMap: map[string]models.StationID{
			"a": 0,
			"b": 1,
			"c": 2,
		},
		DistanceFromStart: []uint32{0, 1, 2},
	}
}

func hasFlowEdge(edges []models.FlowEdge, to models.FlowNodeID, capacity models.Capacity, edgeType models.EdgeType) bool {
	for _, edge := range edges {
		if edge.To == to && edge.Capacity == capacity && edge.Type == edgeType {
			return true
		}
	}
	return false
}
