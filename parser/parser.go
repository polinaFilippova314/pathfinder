package parser

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func ReadData(pathToFile string) ([][]byte, error) {
	var result [][]byte
	var stationData []byte
	var connectionData []byte
	readingStations := false
	readingConnections := false
	var stationCount int
	var connectionCount int
	var connectionBytes int
	var stationBytes int

	file, err := os.Open(pathToFile)

	if err != nil {
		return nil, fmt.Errorf("Error: %v\n", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {

		line := scanner.Text()

		index := strings.IndexByte(line, '#')
		if index != -1 {
			line = line[:index]
		}

		if strings.TrimSpace(line) == "" || strings.TrimSpace(line) == "\n" {
			continue
		}

		if strings.TrimSpace(strings.ToLower(line)) == "stations:" {
			readingStations = true
			readingConnections = false
			continue
		}

		if strings.TrimSpace(strings.ToLower(line)) == "connections:" {
			readingConnections = true
			readingStations = false
			continue
		}

		if readingStations {
			if len(line) > 1000 {
				return nil, fmt.Errorf("Error: Too long station line [%v]", len(line))
			}
			stationData = append(stationData, []byte(line)...)
			stationData = append(stationData, '\n')
			stationCount++
			if stationCount > 10000 {
				return nil, fmt.Errorf("Error: Too many stations [%v]", stationCount)
			}
			stationBytes += len(line)
			if stationBytes > 100_000_000 {
				return nil, fmt.Errorf("Error: Too large combined size of stations [%v]", stationBytes)
			}
		}

		if readingConnections {
			if len(line) > 1000 {
				return nil, fmt.Errorf("Error: Too long connection line [%v]", len(line))
			}
			connectionData = append(connectionData, []byte(line)...)
			connectionData = append(connectionData, '\n')
			connectionCount++
			if connectionCount > 1_500_000 {
				return nil, fmt.Errorf("Error: More than 1.5 million connections, aborting to avoid crashing due to low memory.")
			}
			connectionBytes += len(line)
			if connectionBytes > 200_000_000 {
				return nil, fmt.Errorf("Error: Too large combined size of connections [%v]", connectionBytes)
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("Error: %v", err)
	}
	if len(connectionData) != 0 && string(connectionData[len(connectionData)-1:]) == "\n" {
		connectionData = connectionData[:len(connectionData)-1]
	}

	if len(stationData) != 0 && string(stationData[len(stationData)-1:]) == "\n" {
		stationData = stationData[:len(stationData)-1]
	}

	result = append(result, stationData)
	result = append(result, connectionData)
	return result, nil
}
