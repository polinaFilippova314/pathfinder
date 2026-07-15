package scheduler

import (
	"fmt"
	"pathfinder/models"
	"slices"
	"sort"
)

func DefaultScheduler(paths []models.Path, num int, graph models.Graph) ([]models.Turn, error) {
	if len(paths) == 0 {
		return nil, fmt.Errorf("Error: DefaultScheduler recieved empty path slice [%v]", paths)
	}

	lengthOfPath := CalcLength(paths)
	turns := MinimumFinishTime(lengthOfPath, num)
	distributedTrains := distributeTrains(lengthOfPath, num, turns)
	distributedIndexes := distributeIndexes(num, distributedTrains)
	allTrains := []models.Train{}

	for i, trainIDs := range distributedIndexes {
		for localId, trainID := range trainIDs {
			for stationIndex, station := range paths[i][1:] {
				allTrains = append(allTrains, models.Train{ID: trainID, Station: station, Turn: localId + stationIndex})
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

func TEGTurns(paths []models.TimedPath, horizon models.Time, graph models.Graph) ([]models.Turn, error) {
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

			if current.Time <= previous.Time {
				return nil, fmt.Errorf("Error: TEG path times must increase")
			}
			if current.Station == previous.Station {
				continue
			}
			if current.Time > horizon {
				return nil, fmt.Errorf("Error: TEG path exceeds horizon")
			}
			if int(current.Station) >= len(graph.Stations) {
				return nil, fmt.Errorf("Error: TEG path contains invalid station")
			}

			turnIndex := int(current.Time - 1)
			move := fmt.Sprintf("T%d-%s", trainIndex+1, graph.Stations[current.Station].Name)
			trainTurns[turnIndex].MovingTrains = append(trainTurns[turnIndex].MovingTrains, move)
		}
	}
	return trainTurns, nil
}

func orderTEGTrains(paths []models.TimedPath) ([]models.TimedPath, error) {
	type timedTrain struct {
		path      models.TimedPath
		departure models.Time
	}

	trains := make([]timedTrain, len(paths))
	for pathIndex, path := range paths {
		if len(path) < 2 {
			return nil, fmt.Errorf("Error: TEG path contains no movement")
		}

		foundDeparture := false
		for stepIndex := 1; stepIndex < len(path); stepIndex++ {
			if path[stepIndex].Station == path[stepIndex-1].Station {
				continue
			}
			trains[pathIndex] = timedTrain{path: path, departure: path[stepIndex-1].Time}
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

	orderedPaths := make([]models.TimedPath, len(trains))
	for trainIndex, train := range trains {
		orderedPaths[trainIndex] = train.path
	}
	return orderedPaths, nil
}
