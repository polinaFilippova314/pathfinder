package scheduler

import (
	"math"
	"pathfinder/models"
)

func Flow(paths []models.Path, num int, graph models.Graph) ([]models.Turn, error) {
	return defaultScheduler(paths, num, graph)
}

func timeToFinish(pl []int, trains int) int {
	if len(pl) == 0 {
		return -1
	}
	shortest := math.MaxInt
	longest := 0
	var time int
	var runner int

	for _, length := range pl {
		if length > longest {
			longest = length
		}
		if length < shortest {
			shortest = length
		}
	}

	floor := trains/len(pl) + shortest - 1
	ceil := trains/len(pl) + longest

	for floor < ceil {
		runner = 0
		time = (floor + ceil) / 2
		for _, length := range pl {
			runner += max(0, time-length+1)
		}
		if runner >= trains {
			ceil = time
		} else {
			floor = time + 1
		}

	}
	return floor
}

func timeToFinish(pl []int, trains int) int {
	if len(pl) == 0 {
		return -1
	}
	shortest := math.MaxInt
	longest := 0
	var time int
	var runner int

	for _, length := range pl {
		if length > longest {
			longest = length
		}
		if length < shortest {
			shortest = length
		}
	}

	floor := trains/len(pl) + shortest - 1
	ceil := trains/len(pl) + longest

	for floor < ceil {
		runner = 0
		time = (floor + ceil) / 2
		for _, length := range pl {
			runner += max(0, time-length+1)
		}
		if runner >= trains {
			ceil = time
		} else {
			floor = time + 1
		}

	}
	return floor
}
