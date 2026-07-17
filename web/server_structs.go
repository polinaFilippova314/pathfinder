package web

import (
	"html/template"
	"pathfinder/models"
)

type AnimationMove struct {
	Edge      uint32 `json:"edge"`
	Direction uint8  `json:"direction"`
}

type LayeredLayout struct {
	LayerCount  uint32
	Transitions [][2]models.StationID
	EdgeOffsets map[[2]models.StationID]uint32
}

type Application struct {
	Tmpl            *template.Template
	Networks        []string
	NetworkJSON     []byte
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
