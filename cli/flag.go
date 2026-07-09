package cli

import (
	"flag"
	"fmt"
	"strconv"
)

type Config struct {
	PathToFile     string
	StartStation   string
	EndStation     string
	NumberOfTrains int
	Webpage        bool
	WeightedGraph  bool
}

func Check() (Config, error) {
	var cfg Config
	//extra flag
	flag.BoolVar(&cfg.Webpage, "webpage", false, "create a web page")
	flag.BoolVar(&cfg.Webpage, "w", false, "create a web page")
	flag.BoolVar(&cfg.Webpage, "server", false, "create a web page")

	flag.BoolVar(&cfg.WeightedGraph, "optimised", false, "the path will be optimised by including distance")
	flag.BoolVar(&cfg.WeightedGraph, "o", false, "the path will be optimised by including distance")

	flag.Parse()
	args := flag.Args()

	if cfg.Webpage {
		return cfg, nil
	}

	if len(args) != 4 && !cfg.Webpage {
		return Config{}, fmt.Errorf("Error: Incorrect amount of arguments\n")
	}

	num, err := strconv.Atoi(args[3])

	if err != nil {
		return Config{}, fmt.Errorf("Error: Invalid number of trains\n")
	}

	cfg = Config{
		PathToFile:     args[0],
		StartStation:   args[1],
		EndStation:     args[2],
		NumberOfTrains: num,
	}

	if len(cfg.PathToFile) == 0 || len(cfg.StartStation) == 0 || len(cfg.EndStation) == 0 || num < 1 {
		return Config{}, fmt.Errorf("Error: Invalid arguments\n")
	}
	return cfg, nil
}
