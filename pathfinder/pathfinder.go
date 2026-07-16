package pathfinder

import (
	"pathfinder/models"
)

func Find(start string, end string, graph models.Graph, trains int) ([]models.Path, error) {
	_, result, err := FindMinCostMaxFlowPaths(graph, start, end, models.TrainCount(trains))

	if err != nil {
		return nil, err
	}
	return result, nil
}
