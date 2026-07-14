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
	turns, err := app.buildAnimationTurns()
	if err != nil {
		log.Printf("%v", err)
		return
	}
	w.Header().Set("Content-Type", "application/json")

	if err = json.NewEncoder(w).Encode(turns); err != nil {
		log.Printf("Encoding animation turns: %v", err)
		return
	}

}

func (app *Application) buildAnimationTurns() ([]AnimationTurn, error) {
	var result []AnimationTurn
	result = []AnimationTurn{
		{
			Turn: 0,
			Moves: []AnimationMove{
				{Edge: uint32(0), Direction: uint8(0)},
			},
		},
	}
	return result, nil
}

func (app *Application) formatGraphForOutput() ([]uint16, []uint16, []uint16, []uint16, []uint32) {
	var usedStations, unusedStations, usedEdges, unusedEdges []uint16
	var usedEdgeCosts []uint32
	var seenStations []bool = make([]bool, len(app.Cfg.Graph.Stations))
	// hardcodded two station coordinates an edge between them, for testing.
	// and one station outside that is not used, and edges from that to everything.
	usedStations = append(usedStations, 0, 0, 0, 10, 10, 0)
	unusedStations = append(unusedStations, 4, 7, 0)
	usedEdges = append(usedEdges, 0, 1)
	unusedEdges = append(unusedEdges, 0, 2, 2, 1)
	usedEdgeCosts = append(usedEdgeCosts, 1)

	return usedStations, unusedStations, usedEdges, unusedEdges, usedEdgeCosts
}

func (app *Application) findGraphSize(used, unused []uint16) (GraphSize, GraphSize, uint8) {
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

	var time uint8 = 1
	if len(app.Cfg.Graph.Stations) > 1 {
		time = uint8(((len(used) + len(unused)) / 3) / len(app.Cfg.Graph.Stations))
	}

	return smallSize, bigSize, time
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
}

type Config struct {
	Start   string
	End     string
	Network string
	Trains  models.TrainCount
	Mode    string
	Graph   models.Graph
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
