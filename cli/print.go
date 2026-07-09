package cli

import (
	"fmt"
	"pathfinder/models"
	"strings"
)

func Print(data []models.Turn) {
	for i := range data {
		fmt.Println(strings.Join(data[i].MovingTrains, " "))
	}
}
