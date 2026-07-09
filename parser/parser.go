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
			coordsSlice = append(coordsSlice, []byte(line)...)
			coordsSlice = append(coordsSlice, '\n')
		}
		if edgesWriteFlag {
			edgesSlice = append(edgesSlice, []byte(line)...)
			edgesSlice = append(edgesSlice, '\n')
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("Error: %v", err)
	}
	coordsSlice = coordsSlice[:len(coordsSlice)-1]
	edgesSlice = edgesSlice[:len(edgesSlice)-1]
	result = append(result, coordsSlice)
	result = append(result, edgesSlice)
	return result, nil
}
