package main

import (
	"fmt"
	"os"
	"pathfinder/internal/cli"
	"pathfinder/internal/graph"
	"pathfinder/internal/parser"
	"pathfinder/internal/pathfinder"
	"pathfinder/internal/scheduler"
)

func main() {
	//pare the flags
	args, err := cli.Check()
	if err != nil {
		fmt.Fprint(os.Stderr, err)
	}
	// get the raw data from file
	rawData, err := parser.ReadData(args.PathToFile)
	if err != nil {
		fmt.Fprint(os.Stderr, err)
	}
	//create a graph with a rawdata
	graph, err := graph.Create(rawData)
	if err != nil {
		fmt.Fprint(os.Stderr, err)
	}
	//create paths for start and end stations
	paths, err := pathfinder.Find(args.StartStation, args.EndStation, graph)
	if err != nil {
		fmt.Fprint(os.Stderr, err)
	}
	//create a da

	data, err := scheduler.Flow(paths, args.NumberOfTrains)
	cli.Print(data)
}
