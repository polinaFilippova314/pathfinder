package scheduler

import (
	"fmt"
	"pathfinder/models"
	"slices"
	"strconv"
	"strings"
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

func TEGScheduler(paths []models.Path, g models.Graph) (string, int) {
	max := 0
	if len(paths) == 0 {
		return "", 0
	}
	if len(paths[0]) == 0 {
		return "", 0
	}

	startStationID := paths[0][0]
	var result strings.Builder
	for _, path := range paths {
		if len(path) > max {
			max = len(path)
		}
	}

	slices.Reverse(paths)

	for i := range max {
		if i == 0 {
			continue
		}
		result.WriteString(strconv.Itoa(i))
		result.WriteString(": ")
		for j, path := range paths {
			if i >= len(path) {
				continue
			}
			if path[i] == startStationID {
				continue
			}
			result.WriteString("T")
			result.WriteString(strconv.Itoa(j + 1))
			result.WriteString("-")
			result.WriteString(g.Stations[path[i]].Name)
			result.WriteString(" ")
		}
		result.WriteString("\n")
	}
	return result.String(), max - 1
}
