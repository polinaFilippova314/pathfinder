package main

import (
	"fmt"
	"os"
	"pathfinder/cli"
	"pathfinder/graph"
	"pathfinder/parser"
	"pathfinder/pathfinder"
	"pathfinder/scheduler"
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
	paths, err := pathfinder.PekkoFind(args.StartStation, args.EndStation, graph)
	if err != nil {
		fmt.Fprint(os.Stderr, err)
	}

	//create a slice of turns to use as our final result
	data, err := scheduler.Flow(paths, args.NumberOfTrains)
	cli.Print(data)
}
