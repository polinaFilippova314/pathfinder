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

		schedule, err := scheduler.DefaultScheduler(paths, int(trains), network)
		if err != nil {
			fmt.Fprint(os.Stderr, err)
			return
		}
		stringthing, err := scheduler.Textify(schedule)
		if err != nil {
			fmt.Fprint(os.Stderr, err)
			return
		}

		fmt.Println(stringthing)
		fmt.Println("\nMain pathfinder:", time.Since(solveStarted))
		fmt.Println("Total Time:", time.Since(startTime))
		fmt.Println(paths)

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
