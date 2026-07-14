package scheduler

import (
	"fmt"
	"pathfinder/models"
	"slices"
)

func DefaultScheduler(paths []models.Path, num int, graph models.Graph) ([]models.Turn, error) {
	if len(paths) == 0 {
		return nil, fmt.Errorf("Error: DefaultScheduler recieved empty path slice [%v]", paths)
	}

	lengthOfPath, legCosts := CalcWeightedLengths(paths, graph)
	turns := MinimumFinishTime(lengthOfPath, num)
	distributedTrains := distributeTrains(lengthOfPath, num, turns)
	distributedIndexes := distributeIndexes(num, distributedTrains)
	allTrains := []models.Train{}

	for i, trainIDs := range distributedIndexes {
		for localId, trainID := range trainIDs {
			elapsed := 0

			for legIndex, legCost := range legCosts[i] {
				elapsed += legCost
				allTrains = append(allTrains, models.Train{ID: trainID, Station: paths[i][legIndex+1], Turn: localId + elapsed - 1})
			}
		}
	}

	slices.SortFunc(allTrains, func(a, b models.Train) int {
		return a.ID - b.ID
	})
	result := make([]models.Turn, turns)
	for _, v := range allTrains {
		line := fmt.Sprintf("T%d-%s", v.ID, graph.Stations[v.Station].Name)
		result[v.Turn].MovingTrains = append(result[v.Turn].MovingTrains, line)
	}
	return result, nil
}

func CalcLength(paths []models.Path) []int {
	result := []int{}
	for _, v := range paths {
		result = append(result, len(v)-1)
	}
	return result
}

func CalcWeightedLengths(paths []models.Path, g models.Graph) ([]int, [][]int) {
	totalLengths := make([]int, len(paths))
	legCosts := make([][]int, len(paths))
	for i, path := range paths {
		for j := 1; j < len(path); j++ {
			from := path[j-1]
			to := path[j]
			for _, edgeID := range g.Adjacency[from] {
				if (g.Edges[edgeID].To == to && g.Edges[edgeID].From == from) || (g.Edges[edgeID].To == from && g.Edges[edgeID].From == to) {
					totalLengths[i] += int(g.Edges[edgeID].Cost)
					legCosts[i] = append(legCosts[i], int(g.Edges[edgeID].Cost))
					break
				}
			}
		}
	}
	return totalLengths, legCosts
}

func distributeTrains(lenOfPath []int, num int, turns int) []int {
	result := make([]int, len(lenOfPath))
	for i, v := range lenOfPath {
		result[i] = turns - v + 1
	}
	return result
}

func distributeIndexes(num int, distributedTrains []int) [][]int {
	result := make([][]int, len(distributedTrains))
	index := 1
	for index <= num {
		for i := 0; i < len(distributedTrains); i++ {
			if distributedTrains[i] > 0 {
				result[i] = append(result[i], index)
				distributedTrains[i]--
				index++
			} else {
				continue
			}

		}
	}
	return result
}

func TEGTurns(paths []models.Path, graph models.Graph) ([]models.Turn, error) {
	if len(paths) == 0 {
		return nil, fmt.Errorf("Error: No valid paths slice")
	}
	startStation := paths[0][0]

	var longest int

	for _, path := range paths {
		if len(path) > longest {
			longest = len(path)
		}
	}

	orderedTrains := orderTEGTrains(paths, longest, startStation)

	trainTurns := make([]models.Turn, longest-1)
	for turn := 0; turn < longest; turn++ {
		for train := range orderedTrains {
			if turn >= len(orderedTrains[train]) {
				continue
			}
			if orderedTrains[train][turn] == startStation {
				continue
			}
			trainTurns[turn-1].MovingTrains = append(trainTurns[turn-1].MovingTrains, fmt.Sprintf("T%d-%s", train+1, graph.Stations[orderedTrains[train][turn]].Name))
		}

	}
	return trainTurns, nil
}

func orderTEGTrains(paths []models.Path, longest int, startStation models.StationID) []models.Path {
	var orderedPaths []models.Path
	assigned := make([]bool, len(paths))

	for pathIndex := 1; pathIndex < longest; pathIndex++ {
		for originalIndex, path := range paths {
			if assigned[originalIndex] {
				continue
			}
			if pathIndex >= len(path) {
				continue
			}
			if path[pathIndex] == startStation {
				continue
			}
			orderedPaths = append(orderedPaths, path)
			assigned[originalIndex] = true
		}
	}

	return orderedPaths
}
