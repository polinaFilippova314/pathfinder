package graph

import (
	"fmt"
	"pathfinder/models"
)

func buildStationMap(stations []models.Station) (map[string]models.StationID, error) {
	stationMap := make(map[string]models.StationID)

	for i, station := range stations {
		if v, exists := stationMap[station.Name]; exists {
			return nil, fmt.Errorf("Error: Two stations have the same name %s", stations[v].Name)
		}
		stationMap[station.Name] = models.StationID(uint16(i))
	}

	return stationMap, nil
}
