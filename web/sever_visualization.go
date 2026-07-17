package web

import (
	"math"
	"pathfinder/models"
	"slices"
	"strings"
)

// builds the required data in proper format for animating the train movement, for non TEG graphs
func (app *Application) buildAnimationTurns() [][]AnimationMove {
	seenStations := app.findSeenStations()
	if app.Cfg.Mode == "teg" {
		return app.buildTEGTurns(seenStations)
	}
	return app.buildNormalTurns(seenStations)
}

// builds the train movement from the TEG graph
func (app *Application) buildTEGTurns(seenStations []bool) [][]AnimationMove {
	layout := app.buildLayeredLayout(seenStations)

	turns := make([][]AnimationMove, len(app.TrainTurns))

	for _, path := range app.Paths {
		for stepIndex := 1; stepIndex < len(path); stepIndex++ {
			previous := path[stepIndex-1]
			current := path[stepIndex]
			if stepIndex > len(turns) {
				continue
			}

			edgeOffset, exists := layout.EdgeOffsets[[2]models.StationID{previous, current}]
			if !exists {
				continue
			}
			edgeIndex := uint32(stepIndex-1)*uint32(len(layout.Transitions)) + edgeOffset
			turns[stepIndex-1] = append(turns[stepIndex-1], AnimationMove{Edge: edgeIndex})
		}
	}
	return turns
}

// builds the data for the visualization of edge and nodes for the graph
func (app *Application) buildLayeredLayout(seenStations []bool) LayeredLayout {
	stationIDs := app.endpointStationOrder(seenStations)
	layout := LayeredLayout{
		LayerCount:  uint32(len(app.TrainTurns) + 1),
		EdgeOffsets: make(map[[2]models.StationID]uint32),
	}
	addTransition := func(from, to models.StationID) {
		key := [2]models.StationID{from, to}
		if _, exists := layout.EdgeOffsets[key]; exists {
			return
		}
		layout.EdgeOffsets[key] = uint32(len(layout.Transitions))
		layout.Transitions = append(layout.Transitions, key)
	}

	for _, path := range app.Paths {
		for stepIndex := 1; stepIndex < len(path); stepIndex++ {
			from := path[stepIndex-1]
			to := path[stepIndex]
			if from != to {
				addTransition(from, to)
			}
		}
	}
	for _, stationID := range stationIDs {
		addTransition(stationID, stationID)
	}
	return layout
}

func buildLayeredEdges(layout LayeredLayout, localIndex []uint32) []uint32 {
	edges := make([]uint32, 0, int(layout.LayerCount-1)*len(layout.Transitions)*2)
	vertexIndex := func(station models.StationID, layer uint32) uint32 {
		return uint32(localIndex[station]*layout.LayerCount + layer)
	}
	for turn := uint32(0); turn+1 < layout.LayerCount; turn++ {
		for _, transition := range layout.Transitions {
			edges = append(edges, vertexIndex(transition[0], turn), vertexIndex(transition[1], turn+1))
		}
	}
	return edges
}

func (app *Application) buildNormalTurns(seenStations []bool) [][]AnimationMove {

	edgeLookup := make(map[[2]models.StationID]AnimationMove)
	var outputEdge uint32

	for _, edge := range app.Cfg.Graph.Edges {
		if !seenStations[edge.From] || !seenStations[edge.To] {
			continue
		}
		edgeLookup[[2]models.StationID{edge.From, edge.To}] = AnimationMove{Edge: outputEdge, Direction: 0}
		edgeLookup[[2]models.StationID{edge.To, edge.From}] = AnimationMove{Edge: outputEdge, Direction: 1}
		outputEdge++
	}

	positions := make(map[string]models.StationID)

	turns := make([][]AnimationMove, len(app.TrainTurns))
	startID := app.Cfg.Graph.StationMap[app.Cfg.Start]

	for turnIndex, turnMoves := range app.TrainTurns {
		for _, move := range turnMoves.MovingTrains {
			train, stationName, _ := strings.Cut(move, "-")
			previousID, exists := positions[train]
			if !exists {
				previousID = startID
			}
			nextID := app.Cfg.Graph.StationMap[stationName]

			animationMove, exists := edgeLookup[[2]models.StationID{previousID, nextID}]
			if !exists {
				continue
			}

			turns[turnIndex] = append(turns[turnIndex], animationMove)
			positions[train] = nextID
		}
	}
	return turns
}

func usedStationDistances(graph models.Graph, start models.StationID, seenStations []bool) []int {
	distances := make([]int, len(graph.Stations))
	for stationID := range distances {
		distances[stationID] = -1
	}

	distances[start] = 0
	queue := []models.StationID{start}

	for head := 0; head < len(queue); head++ {
		current := queue[head]
		for _, edgeID := range graph.Adjacency[current] {
			edge := graph.Edges[edgeID]
			next := edge.From
			if next == current {
				next = edge.To
			}
			if !seenStations[next] {
				continue
			}
			if distances[next] != -1 {
				continue
			}
			distances[next] = distances[current] + 1
			queue = append(queue, next)
		}
	}
	return distances
}

func usedStationLayers(graph models.Graph, startID, endID models.StationID, seenStations []bool) map[int][]models.StationID {
	fromStart, fromEnd := usedStationDistances(graph, startID, seenStations), usedStationDistances(graph, endID, seenStations)

	startToEndDistance := fromStart[endID]
	layers := make(map[int][]models.StationID)

	for stationIndex, seen := range seenStations {
		if !seen {
			continue
		}
		layer := fromStart[stationIndex] - fromEnd[stationIndex] + startToEndDistance
		stationID := models.StationID(stationIndex)
		layers[layer] = append(layers[layer], stationID)
	}
	return layers
}

func normalizeCoordinates(graph models.Graph, startID, endID models.StationID, seenStations []bool, paths []models.Path) []models.Coordinate {
	layers := usedStationLayers(graph, startID, endID, seenStations)
	lanes, laneCount := stationLanes(len(graph.Stations), paths, startID, endID)
	coordinates := make([]models.Coordinate, len(graph.Stations))
	centerY := laneCount - 1

	for layer, stationIDs := range layers {
		for _, stationID := range stationIDs {
			y := centerY
			if stationID != startID && stationID != endID && lanes[stationID] >= 0 {
				y = lanes[stationID] * 2
			}
			coordinates[stationID] = models.Coordinate{
				X: uint16(layer),
				Y: uint16(y),
			}
		}
	}

	return coordinates
}

func stationLanes(stationCount int, paths []models.Path, startID, endID models.StationID) ([]int, int) {
	outgoing := make([][]models.StationID, stationCount)
	incoming := make([][]models.StationID, stationCount)

	for _, path := range paths {
		for stepIndex := 1; stepIndex < len(path); stepIndex++ {
			from, to := path[stepIndex-1], path[stepIndex]
			if from == to || int(from) >= stationCount || int(to) >= stationCount {
				continue
			}
			if !slices.Contains(outgoing[from], to) {
				outgoing[from] = append(outgoing[from], to)
				incoming[to] = append(incoming[to], from)
			}
		}
	}

	lanes := make([]int, stationCount)
	for stationID := range lanes {
		lanes[stationID] = -1
	}
	lanes[startID] = 0
	laneCount := 1
	remainingParents := make([]int, stationCount)
	for stationID := range incoming {
		remainingParents[stationID] = len(incoming[stationID])
	}
	queue := []models.StationID{startID}
	processed := make([]bool, stationCount)

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		if processed[current] {
			continue
		}
		processed[current] = true

		if lanes[current] < 0 && current != endID {
			lanes[current] = preferredParentLane(current, incoming, outgoing, lanes)
			if lanes[current] < 0 {
				lanes[current] = laneCount
				laneCount++
			}
		}

		keptCurrentLane := false
		for _, next := range outgoing[current] {
			if next != endID && len(incoming[next]) == 1 && lanes[next] < 0 {
				if !keptCurrentLane {
					lanes[next] = lanes[current]
					keptCurrentLane = true
				} else {
					lanes[next] = laneCount
					laneCount++
				}
			}

			remainingParents[next]--
			if remainingParents[next] == 0 {
				queue = append(queue, next)
			}
		}
	}

	for stationID := range lanes {
		if stationID == int(startID) || stationID == int(endID) || lanes[stationID] >= 0 || len(incoming[stationID]) == 0 {
			continue
		}
		lanes[stationID] = laneCount
		laneCount++
	}
	return lanes, laneCount
}

func preferredParentLane(station models.StationID, incoming, outgoing [][]models.StationID, lanes []int) int {
	for _, parent := range incoming[station] {
		if lanes[parent] >= 0 && len(outgoing[parent]) == 1 {
			return lanes[parent]
		}
	}
	for _, parent := range incoming[station] {
		if lanes[parent] >= 0 {
			return lanes[parent]
		}
	}
	return -1
}

// the top level data formatter for graph building
func (app *Application) formatGraphForOutput() ([]uint16, []uint16, []uint32, []uint32) {
	var usedStations, unusedStations []uint16
	var usedEdges, unusedEdges []uint32
	seenStations := app.findSeenStations()
	localIndex := make([]uint32, len(app.Cfg.Graph.Stations))
	stationIDs := app.endpointStationOrder(seenStations)
	var normalizedCoordinates []models.Coordinate

	if !app.Cfg.CoordinateBased {
		startID := app.Cfg.Graph.StationMap[app.Cfg.Start]
		endID := app.Cfg.Graph.StationMap[app.Cfg.End]
		normalizedCoordinates = normalizeCoordinates(app.Cfg.Graph, startID, endID, seenStations, app.Paths)
	}

	for _, stationID := range stationIDs {
		station := app.Cfg.Graph.Stations[stationID]
		localIndex[stationID] = uint32(len(usedStations) / 3)
		x, y := station.X, station.Y
		if !app.Cfg.CoordinateBased {
			x = normalizedCoordinates[stationID].X
			y = normalizedCoordinates[stationID].Y
		}
		usedStations = append(usedStations, x, y, 0)
	}

	if app.Cfg.Mode != "teg" && app.Cfg.CoordinateBased {
		for stationID, station := range app.Cfg.Graph.Stations {
			if seenStations[stationID] {
				continue
			}
			localIndex[stationID] = uint32(len(unusedStations) / 3)
			unusedStations = append(unusedStations, station.X, station.Y, 0)
		}
	}

	usedCount := uint32(len(usedStations) / 3)

	vertexIndex := func(id models.StationID) uint32 {
		if seenStations[id] {
			return uint32(localIndex[id])
		}
		return uint32(usedCount + localIndex[id])
	}

	if app.Cfg.Mode == "teg" {
		layout := app.buildLayeredLayout(seenStations)
		layerCount := int(layout.LayerCount)
		layeredStations := make([]uint16, 0, len(stationIDs)*layerCount*3)
		for _, stationID := range stationIDs {
			coordinateOffset := int(localIndex[stationID]) * 3
			for layer := 0; layer < layerCount; layer++ {
				layeredStations = append(layeredStations, usedStations[coordinateOffset], usedStations[coordinateOffset+1], uint16(layer))
			}
		}
		usedEdges = buildLayeredEdges(layout, localIndex)
		return layeredStations, nil, usedEdges, nil
	}

	for _, edge := range app.Cfg.Graph.Edges {
		if seenStations[edge.To] && seenStations[edge.From] {
			usedEdges = append(usedEdges, vertexIndex(edge.From), vertexIndex(edge.To))
		} else if app.Cfg.CoordinateBased {
			unusedEdges = append(unusedEdges, vertexIndex(edge.From), vertexIndex(edge.To))
		}
	}
	return usedStations, unusedStations, usedEdges, unusedEdges
}

func (app *Application) endpointStationOrder(seenStations []bool) []models.StationID {
	startID := app.Cfg.Graph.StationMap[app.Cfg.Start]
	endID := app.Cfg.Graph.StationMap[app.Cfg.End]
	stations := []models.StationID{startID, endID}
	for stationIndex, seen := range seenStations {
		stationID := models.StationID(stationIndex)
		if seen && stationID != startID && stationID != endID {
			stations = append(stations, stationID)
		}
	}
	return stations
}

func (app *Application) endpointVertexCounts() (uint16, uint16) {
	if app.Cfg.Mode != "teg" {
		return 1, 1
	}
	layerCount := uint16(len(app.TrainTurns) + 1)
	return layerCount, layerCount
}

func (app *Application) findSeenStations() []bool {
	seen := make([]bool, len(app.Cfg.Graph.Stations))
	if len(seen) == 0 {
		return nil
	}

	seen[app.Cfg.Graph.StationMap[app.Cfg.Start]] = true

	for _, moves := range app.TrainTurns {
		for _, move := range moves.MovingTrains {
			_, station, _ := strings.Cut(move, "-")
			nextID := app.Cfg.Graph.StationMap[station]
			seen[nextID] = true
		}
	}
	return seen
}

func (app *Application) findGraphSize(used, unused []uint16) (GraphSize, GraphSize, uint16) {
	var smaxX, smaxY, bmaxX, bmaxY uint16
	var sminX, sminY, bminX, bminY uint16 = math.MaxUint16, math.MaxUint16, math.MaxUint16, math.MaxUint16
	for i, c := range used {
		if i%3 == 0 {
			if c > smaxX {
				smaxX = c
			}
			if c < sminX {
				sminX = c
			}
		}
		if i%3 == 1 {
			if c > smaxY {
				smaxY = c
			}
			if c < sminY {
				sminY = c
			}
		}
	}

	smallSize := GraphSize{
		MinX: sminX,
		MinY: sminY,
		MaxX: smaxX,
		MaxY: smaxY,
	}

	for i, c := range unused {
		if i%3 == 0 {
			if c > bmaxX {
				bmaxX = c
			}
			if c < bminX {
				bminX = c
			}
		}
		if i%3 == 1 {
			if c > bmaxY {
				bmaxY = c
			}
			if c < bminY {
				bminY = c
			}
		}
	}

	if sminX < bminX {
		bminX = sminX
	}
	if sminY < bminY {
		bminY = sminY
	}
	if smaxX > bmaxX {
		bmaxX = smaxX
	}
	if smaxY > bmaxY {
		bmaxY = smaxY
	}

	bigSize := GraphSize{
		MinX: bminX,
		MinY: bminY,
		MaxX: bmaxX,
		MaxY: bmaxY,
	}

	var layerCount uint16 = 1
	if app.Cfg.Mode == "teg" {
		layerCount = uint16(len(app.TrainTurns) + 1)
	}

	return smallSize, bigSize, layerCount
}

type GraphSize struct {
	MinX, MinY, MaxX, MaxY uint16
}
