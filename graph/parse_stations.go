package graph

import (
	"fmt"
	"pathfinder/models"
	"strconv"
	"strings"
)

func ParseStations(rawData []byte) ([]models.Station, error) {
	stations := []models.Station{}

	if len(rawData) == 0 {
		return stations, fmt.Errorf("Error: No valid stations in input")
	}

	for _, station := range strings.Split(string(rawData), "\n") {
		if station == "" {
			continue
		}
		parts := strings.Split(station, ",")
		if len(parts) != 3 {
			return nil, fmt.Errorf("Error: Invalid station format - %s", station)
		}

		name := strings.TrimSpace(parts[0])
		xs := strings.TrimSpace(parts[1])
		ys := strings.TrimSpace(parts[2])

		if !isNameValid(name) {
			return nil, fmt.Errorf("Error: name of %s is invalid", name)
		}

		if len(name) == 0 || len(xs) == 0 || len(ys) == 0 {
			return nil, fmt.Errorf("Error: Empty station field - %s, %s, %s", name, xs, ys)
		}

		x, err := strconv.Atoi(xs)
		if err != nil {
			return nil, fmt.Errorf("Error: Could not convert to int - %s", xs)
		}
		if x < 0 || x > 65535 {
			return nil, fmt.Errorf("Error: invalid X coordinate - %v", x)
		}

		y, err := strconv.Atoi(ys)
		if err != nil {
			return nil, fmt.Errorf("Error: Could not convert to int - %s", ys)
		}
		if y < 0 || y > 65535 {
			return nil, fmt.Errorf("Error: invalid Y coordinate - %v", y)
		}

		stations = append(stations, models.Station{Name: name, X: uint16(x), Y: uint16(y), Capacity: 1})
		if len(stations) > 10000 {
			return nil, fmt.Errorf("Error: Too many stations, maximum 10000")
		}

	}
	return stations, nil
}
func isNameValid(name string) bool {
	nameRune := []rune(name)
	for _, v := range nameRune {
		if (v >= 'a' && v <= 'z') || (v >= '0' && v <= '9') || v == '_' {
			continue
		}
		return false
	}
	return true
}
