package acceptance_test

import (
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	cmd := exec.Command("go", "build", "-o", "pathfinder_test_binary", ".")
	cmd.Dir = ".."
	err := cmd.Run()
	if err != nil {
		log.Fatal(err)
	}
	code := m.Run()
	os.Remove("../pathfinder_test_binary")
	os.Exit(code)
}
func TestAcceptance(t *testing.T) {
	files, err := filepath.Glob("../data/*_test.txt")
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		t.Run(file, func(tt *testing.T) {
			start, end, trains, turns := parseFile(file)
			cmd := exec.Command("../pathfinder_test_binary", file, start, end, strconv.Itoa(trains))
			output, err := cmd.Output()
			if err != nil {
				tt.Fatal(err)
			}
			var validLines []string
			lines := strings.Split(strings.TrimSpace(string(output)), "\n")
			for _, line := range lines {
				if line != "" && !strings.HasPrefix(line, "Total Time:") {
					validLines = append(validLines, line)
				}
			}
			if len(validLines) > turns {
				tt.Errorf("expected <= %d turns but got %d", turns, len(lines))
			}

		})
	}
}
