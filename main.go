package main

import (
	"fmt"
	"os"
	"pathfinder/cli"
	"pathfinder/graph"
	"pathfinder/models"
	"pathfinder/parser"
	"pathfinder/pathfinder"
	"pathfinder/scheduler"
)

func main() {
	//pare the flags
	args, err := cli.Check()
	if err != nil {
		fmt.Fprint(os.Stderr, err)
		return
	}
	// get the raw data from file
	rawData, err := parser.ReadData(args.PathToFile)
	if err != nil {
		fmt.Fprint(os.Stderr, err)
		return
	}
	//create a graph with a rawdata
	graph, err := graph.Create(rawData, args.StartStation, args.EndStation)
	if err != nil {
		fmt.Fprint(os.Stderr, err)
		return
	}
	//create paths for start and end stations
	paths, err := pathfinder.PekkoFind(args.StartStation, args.EndStation, graph, models.Capacity(args.NumberOfTrains))
	if err != nil {
		fmt.Fprint(os.Stderr, err)
		return
	}


	//create a slice of turns to use as our final result
	data, err := scheduler.Flow(paths, args.NumberOfTrains)
	cli.Print(data)
}
