package scheduler

import (
	"fmt"
	"math"
	"pathfinder/models"
	"sort"
	"strconv"
	"strings"
)

func MinimumFinishTime(pathLengths []int, trains int) int {
	if len(pathLengths) == 0 {
		return -1
	}
	shortest := math.MaxInt
	longest := 0
	var finishTime int
	var finishedTrains int

	for _, length := range pathLengths {
		if length > longest {
			longest = length
		}
		if length < shortest {
			shortest = length
		}
	}

	floor := trains/len(pathLengths) + shortest - 1
	ceil := trains/len(pathLengths) + longest

	for floor < ceil {
		finishedTrains = 0
		finishTime = (floor + ceil) / 2
		for _, length := range pathLengths {
			finishedTrains += max(0, finishTime-length+1)
		}
		if finishedTrains >= trains {
			ceil = finishTime
		} else {
			floor = finishTime + 1
		}
	}
	return floor
}

func Textify(s []models.Turn) (string, error) {
	var result strings.Builder
	if s == nil {
		return "", fmt.Errorf("Empty turn slice")
	}
	for num, turn := range s {
		result.WriteString(strconv.Itoa(num + 1))
		result.WriteString(": ")
		for _, train := range turn.MovingTrains {
			result.WriteString(train)
			result.WriteString(" ")
		}
		result.WriteString("\n")
	}
	return result.String(), nil
}

func CalcLength(paths []models.Path) []int {
	result := []int{}
	for _, v := range paths {
		result = append(result, len(v)-1)
	}
	return result
}

func distributeTrains(lenOfPath []int, turns int) []int {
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
		for i := 0; i < len(distributedTrains) && index <= num; i++ {
			if distributedTrains[i] <= 0 {
				continue
			}
			result[i] = append(result[i], index)
			distributedTrains[i]--
			index++
		}
	}
	return result
}

func TEGTurns(paths []models.Path, horizon models.Time, graph models.Graph) ([]models.Turn, error) {
	if len(paths) == 0 {
		return nil, fmt.Errorf("Error: No valid paths slice")
	}

	orderedTrains, err := orderTEGTrains(paths)
	if err != nil {
		return nil, err
	}

	trainTurns := make([]models.Turn, int(horizon))
	for trainIndex, path := range orderedTrains {
		for stepIndex := 1; stepIndex < len(path); stepIndex++ {
			previous := path[stepIndex-1]
			current := path[stepIndex]

			if current == previous {
				continue
			}
			if models.Time(stepIndex) > horizon {
				return nil, fmt.Errorf("Error: TEG path exceeds horizon")
			}
			if int(current) >= len(graph.Stations) {
				return nil, fmt.Errorf("Error: TEG path contains invalid station")
			}

			turnIndex := stepIndex - 1
			move := fmt.Sprintf("T%d-%s", trainIndex+1, graph.Stations[current].Name)
			trainTurns[turnIndex].MovingTrains = append(trainTurns[turnIndex].MovingTrains, move)
		}
	}
	return trainTurns, nil
}

func orderTEGTrains(paths []models.Path) ([]models.Path, error) {
	type timedTrain struct {
		path      models.Path
		departure int
	}

	trains := make([]timedTrain, len(paths))
	for pathIndex, path := range paths {
		if len(path) < 2 {
			return nil, fmt.Errorf("Error: TEG path contains no movement")
		}

		foundDeparture := false
		for stepIndex := 1; stepIndex < len(path); stepIndex++ {
			if path[stepIndex] == path[stepIndex-1] {
				continue
			}
			trains[pathIndex] = timedTrain{path: path, departure: stepIndex - 1}
			foundDeparture = true
			break
		}
		if !foundDeparture {
			return nil, fmt.Errorf("Error: TEG path contains no movement")
		}
	}

	sort.SliceStable(trains, func(i, j int) bool {
		return trains[i].departure < trains[j].departure
	})

	orderedPaths := make([]models.Path, len(trains))
	for trainIndex, train := range trains {
		orderedPaths[trainIndex] = train.path
	}
	return orderedPaths, nil
}
