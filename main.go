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

	startTime := time.Now()
	args, err := cli.ParseConfig()
	trains := models.TrainCount(args.NumberOfTrains)

	if err != nil {
		fmt.Fprint(os.Stderr, err)
		return
	}

	if !args.Webpage {

		rawData, err := parser.ReadData(args.PathToFile)
		if err != nil {
			fmt.Fprint(os.Stderr, err)
			return
		}

		network, err := graph.Create(rawData, args.StartStation, args.EndStation)
		if err != nil {
			fmt.Fprint(os.Stderr, err)
			return
		}

		_, paths, err := pathfinder.FindMinCostMaxFlowPaths(network, args.StartStation, args.EndStation, trains)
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

		fmt.Println("Total Time:", time.Since(startTime))
		fmt.Println(stringthing)

		return
	}

	if args.Webpage {
		fmt.Println(`   _____                 . . . . . o o o o o
  __|[_]|__ ___________ _______    ____      o
 |[] [] []| [] [] [] [] [_____(__  ][]]_n_n__][.
_|________|_[_________]_[________]_|__|________)<
  oo    oo 'oo      oo ' oo    oo 'oo 0000---oo\_
 ~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~`)
		fmt.Printf("\nServer Started at [localhost%v]\n", port)
		err = web.Server(port)
		if err != nil {
			fmt.Fprint(os.Stderr, err)
			return
		}
		return
	}
}
