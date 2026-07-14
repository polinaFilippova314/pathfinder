package acceptance_test

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

func parseFile(path string) (string, string, int, int) {
	start, end := "", ""
	trains, turns := 0, 0
	file, err := os.Open(path)
	if err != nil {
		return "", "", 0, 0
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.Contains(line, "#") {
			continue
		}
		sliceOfLine := strings.Split(line, " ")
		if len(sliceOfLine) != 3 {
			continue
		}
		if sliceOfLine[0] == "#" {
			switch sliceOfLine[1] {
			case "Start:":
				start = sliceOfLine[2]
			case "End:":
				end = sliceOfLine[2]
			case "Trains:":
				num, err := strconv.Atoi(sliceOfLine[2])
				if err != nil {
					return "", "", 0, 0
				}
				trains = num
			case "Turns:":
				num, err := strconv.Atoi(sliceOfLine[2])
				if err != nil {
					return "", "", 0, 0
				}
				turns = num
			}
		}
		if start != "" && end != "" && trains != 0 && turns != 0 {
			break
		}
	}
	if err := scanner.Err(); err != nil {
		return "", "", 0, 0
	}
	return start, end, trains, turns
}
