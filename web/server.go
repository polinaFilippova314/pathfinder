package web

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"math"
	"net"
	"net/http"
	"path/filepath"
	"pathfinder/graph"
	"pathfinder/models"
	"pathfinder/parser"
	"pathfinder/pathfinder"
	"pathfinder/scheduler"
	"slices"
	"strconv"
	"strings"
	"time"
)

func Server(port string, ctx context.Context) (*http.Server, error) {
	app := Application{}
	mux := app.routes()

	tmpl, err := parseTemplate()
	if err != nil {
		return nil, err
	}
	app.Tmpl = tmpl

	networks, _, err := findNetworks()
	if err != nil {
		fmt.Println("Error building networks, something is wrong - ", err)
	}

	stationMap, err := findAllStations()
	if err != nil {
		fmt.Println("Error building stations, something is wrong - ", err)
	}

	validNetworks := make([]string, 0, len(networks))
	validNetworkMap := make(map[string]int, len(networks))

	for _, name := range networks {
		if _, exists := stationMap[name]; !exists {
			continue
		}
		validNetworkMap[name] = len(validNetworks)
		validNetworks = append(validNetworks, name)
	}

	app.Networks = validNetworks
	app.NetworkMap = validNetworkMap
	app.NetworkStations = stationMap

	srv := &http.Server{
		Addr:    port,
		Handler: mux,
		BaseContext: func(_ net.Listener) context.Context {
			return ctx
		},
	}

	return srv, nil
}

func (app *Application) mainHandler(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()
	data := PageData{}
	//testing of graceful shutdown
	/* fmt.Println("request started")
	time.Sleep(10 * time.Second)
	fmt.Println("request finished") */
	networkStationsBytes, err := json.Marshal(app.NetworkStations)
	if err != nil {
		data.Err = fmt.Sprint(err)
		renderTemplate(w, http.StatusBadRequest, app.Tmpl, data)
		return
	}

	data.NetworkStationsJSON = template.JS(networkStationsBytes)
	data.Networks = app.Networks

	err = app.validateURLParams(r)
	if err != nil {
		if r.URL.Path == "" || fmt.Sprint(err) == "no network" {
			renderTemplate(w, http.StatusOK, app.Tmpl, data)
			return
		}

		data.Err = fmt.Sprint(err)
		renderTemplate(w, http.StatusBadRequest, app.Tmpl, data)
		return
	}
	data.CoordinateBased = app.Cfg.CoordinateBased

	_, turnsTaken, result, err := app.serverPathfinder()
	if err != nil {
		data.Err = fmt.Sprint(err)
		renderTemplate(w, http.StatusBadRequest, app.Tmpl, data)
		return
	}

	data.Result = result
	data.Duration = fmt.Sprint(time.Since(startTime))
	data.Turns = int(turnsTaken)

	renderTemplate(w, http.StatusOK, app.Tmpl, data)
}

func (app *Application) graphHandler(w http.ResponseWriter, r *http.Request) {
	usedStations, unusedStations, usedEdges, unusedEdges, usedEdgeCosts := app.formatGraphForOutput()
	usedSize, unusedSize, time := app.findGraphSize(usedStations, unusedStations)
	startVertexCount, endVertexCount := app.endpointVertexCounts()

	w.Header().Set("Content-Type", "application/octet-stream")

	values := []any{
		uint32(len(usedStations)),
		uint32(len(unusedStations)),
		uint32(len(usedEdges)),
		uint32(len(unusedEdges)),
		usedSize.MinX, usedSize.MinY, usedSize.MaxX, usedSize.MaxY,
		unusedSize.MinX, unusedSize.MinY, unusedSize.MaxX, unusedSize.MaxY,
		uint16(time),
		startVertexCount,
		endVertexCount,
		uint16(0),
	}
	for _, value := range values {
		if err := binary.Write(w, binary.LittleEndian, value); err != nil {
			return
		}
	}

	if err := binary.Write(w, binary.LittleEndian, usedEdgeCosts); err != nil {
		return
	}
	if err := binary.Write(w, binary.LittleEndian, usedStations); err != nil {
		return
	}
	if err := binary.Write(w, binary.LittleEndian, unusedStations); err != nil {
		return
	}
	if err := binary.Write(w, binary.LittleEndian, usedEdges); err != nil {
		return
	}
	if err := binary.Write(w, binary.LittleEndian, unusedEdges); err != nil {
		return
	}
}

type AnimationTurn struct {
	Turn  uint32          `json:"turn"`
	Moves []AnimationMove `json:"moves"`
}

type AnimationMove struct {
	Edge      uint32 `json:"edge"`
	Direction uint8  `json:"direction"`
}

func (app *Application) trainHandler(w http.ResponseWriter, r *http.Request) {
	turns := app.buildAnimationTurns()
	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(turns); err != nil {
		log.Printf("Encoding animation turns: %v", err)
		return
	}

}

type LayeredEdgeKey struct {
	From models.StationID
	To   models.StationID
	Turn uint32
}

func (app *Application) buildAnimationTurns() []AnimationTurn {
	seenStations := app.findSeenStations()
	if app.Cfg.Mode == "teg" {
		return app.buildTEGTurns(seenStations)
	} else {
		return app.buildNormalTurns(seenStations)
	}
}

func (app *Application) buildTEGTurns(seenStations []bool) []AnimationTurn {
	localIndex := make([]uint32, len(app.Cfg.Graph.Stations))
	for stationIndex, stationID := range app.endpointStationOrder(seenStations) {
		localIndex[stationID] = uint32(stationIndex)
	}
	_, _, edgeLookup := app.buildLayeredEdges(seenStations, localIndex)

	turns := make([]AnimationTurn, len(app.TrainTurns))
	for turnIndex := range turns {
		turns[turnIndex] = AnimationTurn{
			Turn:  uint32(turnIndex),
			Moves: []AnimationMove{},
		}
	}

	for _, path := range app.Paths {
		for stepIndex := 1; stepIndex < len(path); stepIndex++ {
			previous := path[stepIndex-1]
			current := path[stepIndex]
			if stepIndex > len(turns) {
				continue
			}

			edgeIndex, exists := edgeLookup[LayeredEdgeKey{From: previous, To: current, Turn: uint32(stepIndex - 1)}]
			if !exists {
				continue
			}
			turns[stepIndex-1].Moves = append(turns[stepIndex-1].Moves, AnimationMove{Edge: edgeIndex})
		}
	}
	return turns
}

func (app *Application) buildLayeredEdges(seenStations []bool, localIndex []uint32) ([]uint16, []uint32, map[LayeredEdgeKey]uint32) {
	layerCount := uint32(len(app.TrainTurns) + 1)
	stationIDs := app.endpointStationOrder(seenStations)
	edgeLookup := make(map[LayeredEdgeKey]uint32)
	var edges []uint16
	var edgeCosts []uint32

	vertexIndex := func(station models.StationID, layer uint32) uint16 {
		return uint16(localIndex[station]*layerCount + layer)
	}
	addEdge := func(key LayeredEdgeKey) {
		edgeLookup[key] = uint32(len(edges) / 2)
		edges = append(edges, vertexIndex(key.From, key.Turn), vertexIndex(key.To, key.Turn+1))
		edgeCosts = append(edgeCosts, 1)
	}

	for turn := uint32(0); turn+1 < layerCount; turn++ {
		for _, edge := range app.Cfg.Graph.Edges {
			if !seenStations[edge.From] || !seenStations[edge.To] {
				continue
			}
			addEdge(LayeredEdgeKey{From: edge.From, To: edge.To, Turn: turn})
			addEdge(LayeredEdgeKey{From: edge.To, To: edge.From, Turn: turn})
		}
		for _, stationID := range stationIDs {
			addEdge(LayeredEdgeKey{From: stationID, To: stationID, Turn: turn})
		}
	}

	return edges, edgeCosts, edgeLookup
}

func (app *Application) buildNormalTurns(seenStations []bool) []AnimationTurn {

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

	turns := make([]AnimationTurn, len(app.TrainTurns))
	for turnIndex := range turns {
		turns[turnIndex] = AnimationTurn{Turn: uint32(turnIndex), Moves: []AnimationMove{}}
	}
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

			turns[turnIndex].Moves = append(turns[turnIndex].Moves, animationMove)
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

func (app *Application) formatGraphForOutput() ([]uint16, []uint16, []uint16, []uint16, []uint32) {
	var usedStations, unusedStations, usedEdges, unusedEdges []uint16
	var usedEdgeCosts []uint32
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

	vertexIndex := func(id models.StationID) uint16 {
		if seenStations[id] {
			return uint16(localIndex[id])
		}
		return uint16(usedCount + localIndex[id])
	}

	if app.Cfg.Mode == "teg" {
		layerCount := len(app.TrainTurns) + 1
		layeredStations := make([]uint16, 0, len(stationIDs)*layerCount*3)
		for _, stationID := range stationIDs {
			coordinateOffset := int(localIndex[stationID]) * 3
			for layer := 0; layer < layerCount; layer++ {
				layeredStations = append(layeredStations, usedStations[coordinateOffset], usedStations[coordinateOffset+1], uint16(layer))
			}
		}
		usedEdges, usedEdgeCosts, _ = app.buildLayeredEdges(seenStations, localIndex)
		return layeredStations, nil, usedEdges, nil, usedEdgeCosts
	}

	for _, edge := range app.Cfg.Graph.Edges {
		if seenStations[edge.To] && seenStations[edge.From] {
			usedEdges = append(usedEdges, vertexIndex(edge.From), vertexIndex(edge.To))
			usedEdgeCosts = append(usedEdgeCosts, 1)
		} else if app.Cfg.CoordinateBased {
			unusedEdges = append(unusedEdges, vertexIndex(edge.From), vertexIndex(edge.To))
		}
	}
	return usedStations, unusedStations, usedEdges, unusedEdges, usedEdgeCosts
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
	startID := app.Cfg.Graph.StationMap[app.Cfg.Start]
	endID := app.Cfg.Graph.StationMap[app.Cfg.End]
	if app.Cfg.Mode != "teg" {
		seenStations := app.findSeenStations()
		return boolCount(seenStations[startID]), boolCount(seenStations[endID])
	}
	layerCount := uint16(len(app.TrainTurns) + 1)
	return layerCount, layerCount
}

func boolCount(value bool) uint16 {
	if value {
		return 1
	}
	return 0
}

func (app *Application) findSeenStations() []bool {
	seen := make([]bool, len(app.Cfg.Graph.Stations))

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

func (app *Application) serverPathfinder() (string, models.Time, string, error) {
	var result string
	var duration time.Duration

	var turns models.Time
	var paths []models.Path
	var err error
	var turnSlice []models.Turn

	dataSource := "./data/" + app.Cfg.Network + ".txt"
	rawData, err := parser.ReadData(dataSource)
	if err != nil {
		return "", 0, "", err
	}

	graph, err := graph.Create(rawData, app.Cfg.Start, app.Cfg.End)
	if err != nil {
		return "", 0, "", err
	}
	app.Cfg.Graph = graph

	switch app.Cfg.Mode {
	case "teg":
		duration, turns, paths, err = pathfinder.SolveTimeExpandedGraph(app.Cfg.Graph, app.Cfg.Start, app.Cfg.End, app.Cfg.Trains)
	case "mcmf":
		duration, paths, err = pathfinder.FindMinCostMaxFlowPaths(app.Cfg.Graph, app.Cfg.Start, app.Cfg.End, app.Cfg.Trains)
	case "dinic":
		duration, paths, err = pathfinder.FindDinicPaths(app.Cfg.Graph, app.Cfg.Start, app.Cfg.End, app.Cfg.Trains)
	case "polinabfs":
		bfsEdgeMap := pathfinder.BuildBFSEdges(graph)
		duration, paths, err = pathfinder.FindAllPath(app.Cfg.Start, app.Cfg.End, app.Cfg.Graph, bfsEdgeMap)
	}
	if err != nil {
		return "", 0, "", err
	}

	app.Paths = paths

	if app.Cfg.Mode == "teg" {
		turnSlice, err = scheduler.TEGTurns(paths, turns, graph)
	} else {
		turnSlice, err = scheduler.DefaultScheduler(paths, int(app.Cfg.Trains), graph)
	}

	if err != nil {
		return "", 0, "", err
	}

	app.TrainTurns = turnSlice

	turns = models.Time(len(turnSlice))

	result, err = scheduler.Textify(turnSlice)
	if err != nil {
		return "", 0, "", err
	}

	return fmt.Sprint(duration), turns, result, nil
}

func (app *Application) validateURLParams(r *http.Request) error {

	network := r.URL.Query().Get("network")
	if _, exists := app.NetworkMap[network]; !exists {
		return fmt.Errorf("no network")
	}

	coordinateBased := r.URL.Query().Get("coordinates") == "true"
	startStation := r.URL.Query().Get("start")
	endStation := r.URL.Query().Get("end")
	startFound := false
	endFound := false
	for _, station := range app.NetworkStations[network] {
		if station == startStation {
			startFound = true
		}
		if station == endStation {
			endFound = true
		}
		if startFound && endFound {
			break
		}
	}
	if !startFound || !endFound {
		return fmt.Errorf("Error: start or end station not found [%v][%v]", startStation, endStation)
	}

	trains, err := strconv.Atoi(r.URL.Query().Get("trains"))
	if err != nil || trains < 1 || trains > 100_000 {
		return fmt.Errorf("Bad number for trains [%v]", trains)

	}

	mode := r.URL.Query().Get("mode")
	if !(mode == "teg" || mode == "mcmf" || mode == "dinic" || mode == "polinabfs") {
		return fmt.Errorf("Error: Unrecognized mode")
	}

	app.Cfg.Network = network
	app.Cfg.Start = startStation
	app.Cfg.End = endStation
	app.Cfg.Trains = models.TrainCount(trains)
	app.Cfg.Mode = mode
	app.Cfg.CoordinateBased = coordinateBased

	return nil
}

func renderTemplate(w http.ResponseWriter, status int, tmpl *template.Template, data PageData) {
	var buf bytes.Buffer

	err := tmpl.ExecuteTemplate(&buf, "index.html", data)
	if err != nil {
		log.Printf("Error: Template execution failed [%v]", err)
		return
	}

	w.WriteHeader(status)
	if _, err := buf.WriteTo(w); err != nil {
		log.Printf("write response: %v", err)
	}
}

func (app *Application) routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/", app.mainHandler)
	mux.HandleFunc("GET /api/graph", app.graphHandler)
	mux.HandleFunc("GET /api/trains", app.trainHandler)

	fileServer := http.FileServer(http.Dir("./web/static/"))
	mux.Handle("GET /static/", http.StripPrefix("/static", fileServer))

	return mux
}

func parseTemplate() (*template.Template, error) {
	tmpl, err := template.ParseFiles("./web/index.html")
	if err != nil {
		return tmpl, fmt.Errorf("Error: Could not parse template [%v]", err)
	}
	return tmpl, nil
}

type Application struct {
	Tmpl            *template.Template
	Networks        []string
	NetworkMap      map[string]int
	NetworkStations map[string][]string
	Cfg             Config
	TrainTurns      []models.Turn
	Paths           []models.Path
}

type Config struct {
	Start           string
	End             string
	Network         string
	Trains          models.TrainCount
	Mode            string
	Graph           models.Graph
	CoordinateBased bool
}

type PageData struct {
	Networks            []string
	NetworkStationsJSON template.JS
	CoordinateBased     bool
	Result              string
	Duration            string
	Turns               int
	Err                 string
}

type GraphData struct {
	StationLocations []uint16
	EdgeIndices      []uint16
	GraphSize        GraphSize
}

func findNetworks() ([]string, map[string]int, error) {
	var networks []string
	netMap := make(map[string]int)

	networkPaths, err := filepath.Glob("data/*.txt")
	if err != nil {
		return nil, nil, err
	}

	for _, net := range networkPaths {
		name := filepath.Base(net)
		name = strings.TrimSuffix(name, ".txt")
		if _, exists := netMap[name]; exists {
			return nil, nil, fmt.Errorf("Two networks have same name.")
		}
		networks = append(networks, name)
		netMap[name] = len(networks) - 1
	}

	return networks, netMap, nil
}

func findAllStations() (map[string][]string, error) {
	stationMap := make(map[string][]string)

	networkPaths, err := filepath.Glob("data/*.txt")
	if err != nil {
		return nil, err
	}

	for _, network := range networkPaths {
		stations, err := findNetworkStations(network)
		if err != nil {
			continue
		}
		name := strings.TrimSuffix(filepath.Base(network), ".txt")
		stationMap[name] = stations
	}

	return stationMap, nil
}

func findNetworkStations(path string) ([]string, error) {
	var stations []string
	rawData, err := parser.ReadData(path)
	if err != nil {
		return nil, err
	}
	wrongStations, err := graph.ParseStations(rawData[0])
	if err != nil {
		return nil, err
	}

	for _, s := range wrongStations {
		stations = append(stations, s.Name)
	}

	return stations, nil
}
