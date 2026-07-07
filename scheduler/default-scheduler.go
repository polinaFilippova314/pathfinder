package scheduler

import (
	"pathfinder/models"
)

func defaultScheduler(paths []models.Path, num int, graph models.Graph) ([]models.Turn, error) {
	result := []models.Turn{}
	lengthOfPath := calcLength(paths)
	turns := timeToFinish(lengthOfPath, num)
	ditridutedTrains := distributeTrains(lengthOfPath, num, turns)

}
func calcLength(paths []models.Path) []int {
	result := []int{}
	for _, v := range paths {
		result = append(result, len(v))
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
