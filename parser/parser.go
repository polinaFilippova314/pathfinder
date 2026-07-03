package parser

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func ReadData(pathToFile string) ([][]byte, error) {
	var result [][]byte
	var coordsSlice []byte
	var edgesSlice []byte
	coordsWriteFlag := false
	edgesWriteFlag := false
	var stationCount int
	var edgeCount int
	var edgeSize int
	var nodeSize int

	file, err := os.Open(pathToFile)

	if err != nil {
		return nil, fmt.Errorf("Error: %v\n", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {

		line := scanner.Text()

		if strings.Contains(line, "stations:") {
			coordsWriteFlag = true
			edgesWriteFlag = false
			continue
		}

		if strings.Contains(line, "connections:") {
			edgesWriteFlag = true
			coordsWriteFlag = false
			continue
		}

		index := strings.IndexByte(line, '#')
		if index != -1 {
			line = line[:index]
		}

		if line == "" || line == "\n" {
			continue
		}

		if coordsWriteFlag {
			if len(line) > 1000 {
				return nil, fmt.Errorf("Error: Too long station line [%v]", len(line))
			}
			coordsSlice = append(coordsSlice, []byte(line)...)
			coordsSlice = append(coordsSlice, '\n')
			stationCount++
			if stationCount > 10000 {
				return nil, fmt.Errorf("Error: Too many stations [%v]", stationCount)
			}
			nodeSize += len(line)
			if nodeSize > 100000000 {
				return nil, fmt.Errorf("Error: Too large combined size of stations [%v]", nodeSize)
			}
		}

		if edgesWriteFlag {
			if len(line) > 1000 {
				return nil, fmt.Errorf("Error: Too long connection line [%v]", len(line))
			}
			edgesSlice = append(edgesSlice, []byte(line)...)
			edgesSlice = append(edgesSlice, '\n')
			edgeCount++
			if edgeCount > 10000000 {
				return nil, fmt.Errorf("Error: More than 10 million connections, aborting to avoid crashing due to low memory.")
			}
			edgeSize += len(line)
			if edgeSize > 200000000 {
				return nil, fmt.Errorf("Error: Too large combined size of edges [%v]", edgeSize)
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("Error: %v", err)
	}
	result = append(result, coordsSlice)
	result = append(result, edgesSlice)
	return result, nil
}
