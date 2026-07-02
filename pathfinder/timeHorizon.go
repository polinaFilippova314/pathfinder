package pathfinder

import "pathfinder/models"

func calcHorizon (maxFlow int, trains models.Capacity, distance uint32) int {
	t := int(trains)
	d := int(distance)
	horizon := (t/maxFlow) + d
	return horizon
}
