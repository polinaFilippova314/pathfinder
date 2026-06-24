package graph

import (
	"fmt"
	"testing"
)

func testCreate(t *testing.T) {
	dataStations := []byte("a, 1, 2 \n b, 3, 4")
	dataConnections := []byte("a-b")
	graph, err := Create([][]byte{dataStations,dataConnections})

	fmt.Println(graph, err)
}
