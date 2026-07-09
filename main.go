package main

import (
	"fmt"
	"os"
	"pathfinder/cli"
	"pathfinder/graph"
	"pathfinder/parser"
	"pathfinder/pathfinder"
	"pathfinder/scheduler"
	"pathfinder/web"
)

const port string = ":8080"

func main() {
	//pare the flags
	args, err := cli.Check()
	if err != nil {
		fmt.Fprint(os.Stderr, err)
		return
		return
	}

	if !args.Webpage {
		// get the raw data from file
		rawData, err := parser.ReadData(args.PathToFile)
		if err != nil {
			fmt.Fprint(os.Stderr, err)
			return
		}
		//create a graph with a rawdata
		graph, err := graph.Create(rawData)
		if err != nil {
			fmt.Fprint(os.Stderr, err)
			return
		}
		//create paths for start and end stations
		paths, err := pathfinder.Find(args.StartStation, args.EndStation, graph)
		if err != nil {
			fmt.Fprint(os.Stderr, err)
			return
		}

		data, err := scheduler.Flow(paths, args.NumberOfTrains)
		cli.Print(data)
	}

	if args.Webpage {
		fmt.Println("Server Started at [localhost:8080]")
		err = web.Server(port)
		if err != nil {
			fmt.Fprint(os.Stderr, err)
			return
		}
	}
}
