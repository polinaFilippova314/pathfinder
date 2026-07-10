package graph

import (
	"fmt"
	"pathfinder/models"
)

func ParseCoordinates(stations []models.Station) (map[models.Coordinate]models.StationID, error) {
	coordMap := make(map[models.Coordinate]models.StationID)
	for i, station := range stations {
		coords := models.Coordinate{X: station.X, Y: station.Y}
		if v, exists := coordMap[coords]; exists {
			return nil, fmt.Errorf("Error: Second station existing coordinates. Old: %v - New: %v", stations[v].Name, station.Name)
		}
		coordMap[coords] = models.StationID(i)
	}

	return coordMap, nil
}
