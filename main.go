package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"pathfinder/cli"
	"pathfinder/graph"
	"pathfinder/models"
	"pathfinder/parser"
	"pathfinder/pathfinder"
	"pathfinder/scheduler"
	"pathfinder/web"
	"syscall"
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
		var srv *http.Server
		// Setup signal context
		mainCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)

		defer stop()
		// Ensure in-flight requests aren't cancelled immediately on SIGTERM
		ongoingCtx, stopOngoingGracefuly := context.WithCancel(context.Background())
		fmt.Println(`   _____                 . . . . . o o o o o
  __|[_]|__ ___________ _______    ____      o
 |[] [] []| [] [] [] [] [_____(__  ][]]_n_n__][.
_|________|_[_________]_[________]_|__|________)<
  oo    oo 'oo      oo ' oo    oo 'oo 0000---oo\_
 ~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~`)
		fmt.Printf("\nServer Started at [localhost:%v]\n", port)
		srv, err = web.Server(port, ongoingCtx)
		if err != nil {
			fmt.Fprint(os.Stderr, err)
			return
		}
		go func() {
			if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				fmt.Println("server error:", err)
			}
		}()
		// wait for the signal
		<-mainCtx.Done()
		stop()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		//stop acceptinng new requests and waits for in-flight ones to finish
		errShutdown := srv.Shutdown(shutdownCtx)
		stopOngoingGracefuly()
		if errShutdown != nil {
			fmt.Println("shutdown error:", errShutdown)
		}
	}
}
