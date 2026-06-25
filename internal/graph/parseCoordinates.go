package graph

import (
	"fmt"
	"pathfinder/internal/models"
)

func parseCoordinates(stations []models.Station) (map[models.Coordinate]uint16, error) {
	coordMap := make(map[models.Coordinate]uint16)
	for i, station := range stations {
		coords := models.Coordinate{X: station.X, Y: station.Y}
		if v, exists := coordMap[coords]; exists {
			return nil, fmt.Errorf("Error: Second station existing coordinates. Old: %v - New: %v", v, station.Name)
		}
		coordMap[coords] = uint16(i)
	}

	return coordMap, nil
}
