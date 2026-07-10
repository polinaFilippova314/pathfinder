package pathfinder

import (
	"pathfinder/models"
)

func calculateHorizon(maxFlow models.TrainCount, trains models.TrainCount, distance int) int {
	t := int(trains)
	d := int(distance)
	flow := int(maxFlow)
	batches := (int(t) + flow - 1) / flow
	horizon := batches + int(d) - 1
	return horizon
}
