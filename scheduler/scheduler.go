package scheduler

import (
	"fmt"
	"pathfinder/models"
	"slices"
)

func Flow(paths []models.Path, num int, graph models.Graph) ([]models.Turn, error) {
	return DefaultScheduler(paths, num, graph)
}

func DefaultScheduler(paths []models.Path, num int, graph models.Graph) ([]models.Turn, error) {
	if len(paths) == 0 {
		return nil, fmt.Errorf("Error: DefaultScheduler recieved empty path slice [%v]", paths)
	}

	lengthOfPath := CalcLength(paths)
	turns := MinimumFinishTime(lengthOfPath, num)
	distributedTrains := distributeTrains(lengthOfPath, turns)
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
