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
	"time"
)

func main() {

	//parse the flags
	firstTime := time.Now()
	args, err := cli.Check()
	if err != nil {
		fmt.Fprint(os.Stderr, err)
		return
	}
	fmt.Println("Initial Check:", time.Since(firstTime))

	// get the raw data from file
	secondTime := time.Now()
	rawData, err := parser.ReadData(args.PathToFile)
	if err != nil {
		fmt.Fprint(os.Stderr, err)
		return
	}
	fmt.Println("Data reading:", time.Since(secondTime))

	//create a graph with a rawdata
	thirdTime := time.Now()
	graph, err := graph.Create(rawData, args.StartStation, args.EndStation)
	if err != nil {
		fmt.Fprint(os.Stderr, err)
		return
	}
	fmt.Println("Graph Creation:", time.Since(thirdTime))

	//create paths for start and end stations
	fourthTime := time.Now()
	paths, err := pathfinder.PekkoFind(args.StartStation, args.EndStation, graph, models.Capacity(args.NumberOfTrains))
	if err != nil {
		fmt.Fprint(os.Stderr, err)
		return
	}
	fmt.Println("Main pathfinder:", time.Since(fourthTime))

	//create a slice of turns to use as our final result
	data, err := scheduler.Flow(paths, args.NumberOfTrains)
	if err != nil {
		fmt.Fprint(os.Stderr, err)
		return
	}

	cli.Print(data)
	fmt.Println("Total runtime:", time.Since(firstTime))
}
