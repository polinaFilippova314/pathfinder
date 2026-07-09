package web

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"path/filepath"
	"pathfinder/graph"
	"pathfinder/parser"
	"strings"
)

func Server(port string) error {
	app := Application{}
	mux := app.routes()

	tmpl, err := parseTemplate()
	if err != nil {
		return err
	}
	app.Tmpl = tmpl

	networks, netMap, err := findNetworks()
	if err != nil {
		fmt.Println("Error building networks, something is wrong - ", err)
	}
	app.Networks = networks
	app.NetworkMap = netMap

	stationMap, err := findAllStations()
	if err != nil {
		fmt.Println("Error building stations, something is wrong - ", err)
	}
	app.NetworkStations = stationMap

	err = http.ListenAndServe(port, mux)
	if err != nil {
		return fmt.Errorf("Error: Launching server failed [%v]", err)
	}
	return nil
}

func (app *Application) mainHandler(w http.ResponseWriter, r *http.Request) {
	data := PageData{}
	networkStationsBytes, err := json.Marshal(app.NetworkStations)
	if err != nil {
		fmt.Println("Error Marshalling the NetworkStations")
	}
	data.NetworkStationsJSON = template.JS(networkStationsBytes)
	data.Networks = app.Networks

	/* currentNetwork := r.URL.Query().Get("network")
	startStation := r.URL.Query().Get("start")
	endStation := r.URL.Query().Get("end")
	trains, err := strconv.Atoi(r.URL.Query().Get("trains"))
	if err != nil {
		fmt.Println("Bad number for trains, cannot convert")
	}
	//build graph for the network in question
	paths := Pathfinder(graph, startStation, endStation)
	schedle := Scheduler(paths, trains)
	//shove the schedule into the html template and show it.
	*/

	renderTemplate(w, r, http.StatusOK, app.Tmpl, data)
}

func renderTemplate(w http.ResponseWriter, r *http.Request, status int, tmpl *template.Template, data PageData) {
	var buf bytes.Buffer

	err := tmpl.ExecuteTemplate(&buf, "index.gohtml", data)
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
	fileServer := http.FileServer(http.Dir("./web/static/"))
	mux.Handle("GET /static/", http.StripPrefix("/static", fileServer))

	return mux
}

func parseTemplate() (*template.Template, error) {
	tmpl, err := template.ParseFiles("./web/index.gohtml")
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
}

type PageData struct {
	Networks            []string
	NetworkStationsJSON template.JS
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
