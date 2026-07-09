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
	"pathfinder/web"
	"time"
)

const port string = ":8080"

func main() {

	//parse the flags
	startTime := time.Now()
	args, err := cli.ParseConfig()
	trains := models.TrainCount(args.NumberOfTrains)

	if err != nil {
		fmt.Fprint(os.Stderr, err)
		return
	}

	if !args.Webpage {
		fmt.Println("\nInitial Check:", time.Since(startTime))

		// get the raw data from file
		readStarted := time.Now()
		rawData, err := parser.ReadData(args.PathToFile)
		if err != nil {
			fmt.Fprint(os.Stderr, err)
			return
		}
		fmt.Println("Data reading:", time.Since(readStarted))

		//create a graph with a rawdata
		graphStarted := time.Now()
		network, err := graph.Create(rawData, args.StartStation, args.EndStation)
		if err != nil {
			fmt.Fprint(os.Stderr, err)
			return
		}
		fmt.Println("Graph Creation:", time.Since(graphStarted))

		//create paths for start and end stations
		solveStarted := time.Now()
		paths, err := pathfinder.FindPaths(args.StartStation, args.EndStation, network, trains)
		//paths, err := pathfinder.Find(args.StartStation, args.EndStation, network)
		if err != nil {
			fmt.Fprint(os.Stderr, err)
			return
		}
		fmt.Println("Main pathfinder:", time.Since(solveStarted))

		//create a slice of turns to use as our final result
		data, err := scheduler.Flow(paths, args.NumberOfTrains, network)
		if err != nil {
			fmt.Fprint(os.Stderr, err)
			return
		}
		cli.Print(data)

		data2, err := pathfinder.Find(args.StartStation, args.EndStation, network)
		if err != nil {
			fmt.Fprint(os.Stderr, err)
			return
		}
		fmt.Println("PolinaFinder")
		fmt.Println(data2)

		//cli.Print(data)
		return
	}

	if args.Webpage {
		fmt.Println("Server Started at [localhost:8080]")
		err = web.Server(port)
		if err != nil {
			fmt.Fprint(os.Stderr, err)
			return
		}
		return
	}

}
