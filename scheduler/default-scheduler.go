package scheduler

import (
	"fmt"
	"pathfinder/models"
	"slices"
	"strconv"
	"strings"
)

func DefaultScheduler(paths []models.Path, num int, graph models.Graph) ([]models.Turn, error) {
	lengthOfPath := calcLength(paths)
	turns := MinimumFinishTime(lengthOfPath, num)
	distributedTrains := distributeTrains(lengthOfPath, num, turns)
	distributedIndexes := distributeIndexes(num, distributedTrains)
	allTrains := []models.Train{}
	for i, v := range distributedIndexes {
		for localId, x := range v {
			for j := 1; j < len(paths[i]); j++ {
				allTrains = append(allTrains, models.Train{ID: x, Station: paths[i][j], Turn: localId + j - 1})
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
func calcLength(paths []models.Path) []int {
	result := []int{}
	for _, v := range paths {
		result = append(result, len(v)-1)
	}
	return result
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
			if distributedTrains[i] != 0 {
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
