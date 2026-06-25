package graph

import (
	"fmt"
	"pathfinder/internal/models"
)

func buildStationMap(stations []models.Station) (map[string]uint16, error) {
	stationMap := make(map[string]uint16)

	for i, station := range stations {
		if v, exists := stationMap[station.Name]; exists {
			return nil, fmt.Errorf("Error: Two stations have the same name %s", stations[v].Name)
		}
		stationMap[station.Name] = uint16(i)
	}

	return stationMap, nil
}
