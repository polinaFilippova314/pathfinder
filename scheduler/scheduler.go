package scheduler

import (
	"fmt"
	"math"
	"pathfinder/models"
	"strconv"
	"strings"
)

func Flow(paths []models.Path, num int, graph models.Graph) ([]models.Turn, error) {
	return DefaultScheduler(paths, num, graph)
}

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
