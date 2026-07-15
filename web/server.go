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

	w.Header().Set("Content-Type", "application/octet-stream")

	values := []any{
		uint32(len(usedStations)),
		uint32(len(unusedStations)),
		uint32(len(usedEdges)),
		uint32(len(unusedEdges)),
		usedSize.MinX, usedSize.MinY, usedSize.MaxX, usedSize.MaxY,
		unusedSize.MinX, unusedSize.MinY, unusedSize.MaxX, unusedSize.MaxY,
		uint16(time),
		uint16(0),
		uint16(0),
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
	Turn  uint8           `json:"turn"`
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

type TemporalAnimationKey struct {
	From    models.StationID
	To      models.StationID
	Arrival uint32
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
	edgeLookup := make(map[TemporalAnimationKey]AnimationMove)
	layerCount := uint32(len(app.TrainTurns) + 1)
	var outputEdge uint32

	for _, edge := range app.Cfg.Graph.Edges {
		if !seenStations[edge.From] || !seenStations[edge.To] {
			continue
		}
		cost := uint32(edge.Cost)

		for departure := uint32(0); departure+cost < layerCount; departure++ {
			arrival := departure + cost

			edgeLookup[TemporalAnimationKey{From: edge.From, To: edge.To, Arrival: arrival}] = AnimationMove{Edge: outputEdge, Direction: 0}
			outputEdge++

			edgeLookup[TemporalAnimationKey{From: edge.To, To: edge.From, Arrival: arrival}] = AnimationMove{Edge: outputEdge, Direction: 0}
			outputEdge++
		}
	}

	positions := make(map[string]models.StationID)
	startID := app.Cfg.Graph.StationMap[app.Cfg.Start]

	turns := make(
		[]AnimationTurn,
		len(app.TrainTurns),
	)
	for turnIndex, turnMoves := range app.TrainTurns {
		animationTurn := AnimationTurn{
			Turn:  uint8(turnIndex),
			Moves: []AnimationMove{},
		}
		arrival := uint32(turnIndex + 1)

		for _, move := range turnMoves.MovingTrains {
			train, stationName, ok := strings.Cut(move, "-")
			if !ok {
				log.Printf("invalid train movement: %q", move)
				continue
			}

			previousID, exists := positions[train]
			if !exists {
				previousID = startID
			}
			nextID, exists := app.Cfg.Graph.StationMap[stationName]
			if !exists {
				log.Printf("unknown movement station: %q", stationName)
				continue
			}
			key := TemporalAnimationKey{
				From:    previousID,
				To:      nextID,
				Arrival: arrival,
			}
			animationMove, exists := edgeLookup[key]
			if !exists {
				continue
			}
			animationTurn.Moves = append(animationTurn.Moves, animationMove)
			positions[train] = nextID
		}
		turns[turnIndex] = animationTurn
	}
	return turns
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
	startID := app.Cfg.Graph.StationMap[app.Cfg.Start]

	for turnIndex, turnMoves := range app.TrainTurns {
		animationTurn := AnimationTurn{
			Turn:  uint8(turnIndex),
			Moves: []AnimationMove{},
		}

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

			animationTurn.Moves = append(animationTurn.Moves, animationMove)
			positions[train] = nextID
		}
		turns[turnIndex] = animationTurn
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

func normalizeUsedCoordinates(graph models.Graph, startID, endID models.StationID, seenStations []bool, paths []models.Path) []models.Coordinate {
	layers := usedStationLayers(graph, startID, endID, seenStations)
	lanes, laneCount := usedStationLanes(len(graph.Stations), paths, startID, endID)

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

func (app *Application) formatGraphForOutput() ([]uint16, []uint16, []uint16, []uint16, []uint32) {
	var timedStations, usedStations, unusedStations, usedEdges, unusedEdges []uint16
	var usedEdgeCosts []uint32
	var seenStations []bool = app.findSeenStations()
	localIndex := make([]uint32, len(app.Cfg.Graph.Stations))

	var normalizedCooridinates []models.Coordinate

	if app.Cfg.Weighted {
		startID := app.Cfg.Graph.StationMap[app.Cfg.Start]
		endID := app.Cfg.Graph.StationMap[app.Cfg.End]
		normalizedCooridinates = normalizeUsedCoordinates(app.Cfg.Graph, startID, endID, seenStations, app.Paths)
	}

	for stationID, station := range app.Cfg.Graph.Stations {
		if seenStations[stationID] {
			localIndex[stationID] = uint32(len(usedStations) / 3)
			x, y := station.X, station.Y
			if app.Cfg.Weighted {
				x = normalizedCooridinates[stationID].X
				y = normalizedCooridinates[stationID].Y
			}
			usedStations = append(usedStations, x, y, 0)
		} else if app.Cfg.Mode != "teg" && !app.Cfg.Weighted {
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

	if app.Cfg.Mode != "teg" {
		for _, edge := range app.Cfg.Graph.Edges {
			if seenStations[edge.To] && seenStations[edge.From] {
				usedEdges = append(usedEdges, vertexIndex(edge.From), vertexIndex(edge.To))
				usedEdgeCosts = append(usedEdgeCosts, uint32(edge.Cost))
			} else if !app.Cfg.Weighted {
				unusedEdges = append(unusedEdges, vertexIndex(edge.From), vertexIndex(edge.To))
			}
		}
	}

	layerCount := uint32(len(app.TrainTurns) + 1)

	if app.Cfg.Mode == "teg" {
		for time := range layerCount {
			for i := 0; i < len(usedStations)-2; i += 3 {
				timedStations = append(timedStations, usedStations[i], usedStations[i+1], uint16(time))
			}
		}
	} else {
		timedStations = usedStations
	}

	if app.Cfg.Mode == "teg" {
		for _, edge := range app.Cfg.Graph.Edges {
			if !seenStations[edge.To] || !seenStations[edge.From] {
				continue
			}
			cost := uint32(edge.Cost)
			for departure := uint32(0); departure+cost < layerCount; departure++ {
				arrival := departure + cost

				forwardFrom := departure*usedCount + localIndex[edge.From]
				forwardTo := arrival*usedCount + localIndex[edge.To]

				backwardFrom := departure*usedCount + localIndex[edge.To]
				backwardTo := arrival*usedCount + localIndex[edge.From]

				usedEdges = append(usedEdges, uint16(forwardFrom), uint16(forwardTo), uint16(backwardFrom), uint16(backwardTo))
				usedEdgeCosts = append(usedEdgeCosts, cost, cost)
			}
		}

		waitStations := []models.StationID{app.Cfg.Graph.StationMap[app.Cfg.Start], app.Cfg.Graph.StationMap[app.Cfg.End]}
		for _, stationID := range waitStations {
			for time := uint32(0); time < layerCount-1; time++ {
				from := time*usedCount + localIndex[stationID]
				to := (time+1)*usedCount + localIndex[stationID]

				usedEdges = append(usedEdges, uint16(from), uint16(to))
				usedEdgeCosts = append(usedEdgeCosts, 1)
			}
		}
	}

	usedStations = usedStations[:0]

	return timedStations, unusedStations, usedEdges, unusedEdges, usedEdgeCosts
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

func usedStationLanes(stationCount int, paths []models.Path, startID, endID models.StationID) ([]int, int) {
	lanes := make([]int, stationCount)
	for stationID := range lanes {
		lanes[stationID] = -1
	}

	laneCount := 0

	for _, path := range paths {
		lane := -1
		hasIntermediateStation := false

		for _, stationID := range path {
			if stationID == startID ||
				stationID == endID {
				continue
			}

			hasIntermediateStation = true

			if lanes[stationID] >= 0 {
				lane = lanes[stationID]
				break
			}
		}

		if !hasIntermediateStation {
			continue
		}

		if lane < 0 {
			lane = laneCount
			laneCount++
		}
		for _, stationID := range path {
			if stationID == startID ||
				stationID == endID {
				continue
			}

			if lanes[stationID] < 0 {
				lanes[stationID] = lane
			}
		}
	}
	if laneCount == 0 {
		laneCount = 1
	}
	return lanes, laneCount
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
		turnSlice, err = scheduler.TEGTurns(paths, graph)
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

	weighted := r.URL.Query().Get("weighted") == "true"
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
	app.Cfg.Weighted = weighted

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
	Start    string
	End      string
	Network  string
	Trains   models.TrainCount
	Mode     string
	Graph    models.Graph
	Weighted bool
}

type PageData struct {
	Networks            []string
	NetworkStationsJSON template.JS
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
