package parser

import (
	"flag"
	"fmt"
	"math"
	"strconv"
)

type Config struct {
	PathToFile     string
	StartStation   string
	EndStation     string
	NumberOfTrains int
	Webpage        bool
}

func ParseConfig() (Config, error) {
	var cfg Config
	//extra flag
	flag.BoolVar(&cfg.Webpage, "webpage", false, "create a web page")
	flag.BoolVar(&cfg.Webpage, "w", false, "create a web page")
	flag.BoolVar(&cfg.Webpage, "server", false, "create a web page")

	flag.Parse()
	args := flag.Args()

	if cfg.Webpage {
		return cfg, nil
	}

	if len(args) != 4 && !cfg.Webpage {
		return Config{}, fmt.Errorf("Error: Incorrect amount of arguments\n")
	}

	num, err := strconv.Atoi(args[3])

	if err != nil || num < 1 || num > 1_000_000 {
		return Config{}, fmt.Errorf("Error: Invalid number of trains\n")
	}

	cfg.PathToFile = args[0]
	cfg.StartStation = args[1]
	cfg.EndStation = args[2]
	cfg.NumberOfTrains = num

	if len(cfg.PathToFile) == 0 || len(cfg.StartStation) == 0 || len(cfg.EndStation) == 0 || num < 1 {
		return Config{}, fmt.Errorf("Error: Invalid arguments\n")
	}

	if num > math.MaxUint32 {
		return Config{}, fmt.Errorf("Error: Too many trains, max is %v", math.MaxUint32)
	}

	return cfg, nil
}
