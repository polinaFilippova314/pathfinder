package pathfinder

import "pathfinder/models"

func calculateHorizon(maxFlow int, trains models.Capacity, distance uint32) int {
	t := int(trains)
	d := int(distance)
	batches := (int(t) + maxFlow - 1) / maxFlow
	horizon := batches + int(d) - 1
	return horizon
}
