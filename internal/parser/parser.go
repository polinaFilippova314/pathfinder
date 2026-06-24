package parser

import (
	"bufio"
	"fmt"
	"os"
)

func ReadData(pathToFile string) ([][]byte, error) {
	var coordsSlice []byte
	var edgesSlice []byte
	file, err := os.Open(pathToFile)
	if err != nil {
		return nil, fmt.Errorf("Error: %v\n", err)
	}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
	}
	return nil, nil
}
