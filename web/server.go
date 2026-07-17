package web

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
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

// core server statrup, building the minimal data reqired to function
func Server(port string, ctx context.Context) (*http.Server, error) {
	app := Application{}
	mux := app.routes()

	tmpl, err := parseTemplate()
	if err != nil {
		return nil, err
	}
	app.Tmpl = tmpl

	networks, err := findNetworks()
	if err != nil {
		return nil, fmt.Errorf("Error building networks, something is wrong - %v", err)
	}

	stationMap, err := findAllStations()
	if err != nil {
		return nil, fmt.Errorf("Error building stations, something is wrong - %v", err)

	}

	validNetworks := make([]string, 0, len(networks))
	for _, name := range networks {
		if _, exists := stationMap[name]; !exists {
			continue
		}
		validNetworks = append(validNetworks, name)
	}

	app.Networks = validNetworks
	app.NetworkStations = stationMap
	networkStationsBytes, err := json.Marshal(app.NetworkStations)
	if err != nil {
		return nil, fmt.Errorf("Errr: Failed to marshal network data")
	}
	app.NetworkJSON = networkStationsBytes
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

	data.NetworkStationsJSON = template.JS(app.NetworkJSON)
	data.Networks = app.Networks

	err := app.validateURLParams(r)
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

	turnsTaken, result, err := app.serverPathfinder()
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
	usedStations, unusedStations, usedEdges, unusedEdges := app.formatGraphForOutput()
	usedSize, unusedSize, time := app.findGraphSize(usedStations, unusedStations)
	startVertexCount, endVertexCount := app.endpointVertexCounts()

	w.Header().Set("Content-Type", "application/octet-stream")

	const headerSize = 38

	stationBytes := (len(usedStations) + len(unusedStations)) * 2
	paddingSize := (4 - (headerSize+stationBytes)%4) % 4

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
	}

	for _, value := range values {
		if err := binary.Write(w, binary.LittleEndian, value); err != nil {
			return
		}
	}

	if err := binary.Write(w, binary.LittleEndian, usedStations); err != nil {
		return
	}
	if err := binary.Write(w, binary.LittleEndian, unusedStations); err != nil {
		return
	}

	if paddingSize > 0 {
		padding := make([]byte, paddingSize)
		if _, err := w.Write(padding); err != nil {
			return
		}
	}

	if err := binary.Write(w, binary.LittleEndian, usedEdges); err != nil {
		return
	}
	if err := binary.Write(w, binary.LittleEndian, unusedEdges); err != nil {
		return
	}
}

func (app *Application) trainHandler(w http.ResponseWriter, r *http.Request) {
	turns := app.buildAnimationTurns()
	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(turns); err != nil {
		log.Printf("Encoding animation turns: %v", err)
		return
	}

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

func (app *Application) serverPathfinder() (models.Time, string, error) {
	var result string

	var turns models.Time
	var paths []models.Path
	var err error
	var turnSlice []models.Turn

	dataSource := "./data/" + app.Cfg.Network + ".txt"
	rawData, err := parser.ReadData(dataSource)
	if err != nil {
		return 0, "", err
	}

	networkGraph, err := graph.Create(rawData, app.Cfg.Start, app.Cfg.End)
	if err != nil {
		return 0, "", err
	}
	app.Cfg.Graph = networkGraph

	switch app.Cfg.Mode {
	case "teg":
		_, turns, paths, err = pathfinder.SolveTimeExpandedGraph(app.Cfg.Graph, app.Cfg.Start, app.Cfg.End, app.Cfg.Trains)
	case "mcmf":
		_, paths, err = pathfinder.FindMinCostMaxFlowPaths(app.Cfg.Graph, app.Cfg.Start, app.Cfg.End, app.Cfg.Trains)
	case "dinic":
		_, paths, err = pathfinder.FindDinicPaths(app.Cfg.Graph, app.Cfg.Start, app.Cfg.End, app.Cfg.Trains)
	case "polinabfs":
		_, paths, err = pathfinder.GreedyBFS(app.Cfg.Start, app.Cfg.End, app.Cfg.Graph)
	}
	if err != nil {
		return 0, "", err
	}

	app.Paths = paths

	if app.Cfg.Mode == "teg" {
		turnSlice, err = scheduler.TEGTurns(paths, turns, networkGraph)
	} else {
		turnSlice, err = scheduler.DefaultScheduler(paths, int(app.Cfg.Trains), networkGraph)
	}

	if err != nil {
		return 0, "", err
	}

	app.TrainTurns = turnSlice

	turns = models.Time(len(turnSlice))

	result, err = scheduler.Textify(turnSlice)
	if err != nil {
		return 0, "", err
	}

	return turns, result, nil
}

func (app *Application) validateURLParams(r *http.Request) error {

	network := r.URL.Query().Get("network")
	stations, exists := app.NetworkStations[network]
	if !exists {
		return fmt.Errorf("no network")
	}

	coordinateBased := r.URL.Query().Get("coordinates") == "true"
	startStation := r.URL.Query().Get("start")
	endStation := r.URL.Query().Get("end")
	startFound := false
	endFound := false
	for _, station := range stations {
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

func findNetworks() ([]string, error) {
	var networks []string
	seen := make(map[string]struct{})

	networkPaths, err := filepath.Glob("data/*.txt")
	if err != nil {
		return nil, err
	}

	for _, net := range networkPaths {
		name := filepath.Base(net)
		name = strings.TrimSuffix(name, ".txt")
		if _, exists := seen[name]; exists {
			return nil, fmt.Errorf("Two networks have same name.")
		}
		networks = append(networks, name)
		seen[name] = struct{}{}
	}

	return networks, nil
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
	seenStations := make(map[string]struct{})
	seenCoords := make(map[[2]uint16]struct{})
	var stations []string
	rawData, err := parser.ReadData(path)
	if err != nil {
		return nil, err
	}

	parsedStations, err := graph.ParseStations(rawData[0])
	if err != nil {
		return nil, err
	}

	for _, s := range parsedStations {
		if _, exists := seenStations[s.Name]; exists {
			return nil, fmt.Errorf("Duplicate stations")
		}
		if _, exists := seenCoords[[2]uint16{s.X, s.Y}]; exists {
			return nil, fmt.Errorf("Duplicate coordinates")
		}
		stations = append(stations, s.Name)
		seenStations[s.Name] = struct{}{}
		seenCoords[[2]uint16{s.X, s.Y}] = struct{}{}
	}

	return stations, nil
}
