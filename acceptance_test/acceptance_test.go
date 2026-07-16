package acceptance_test

import (
<<<<<<< HEAD
<<<<<<< HEAD
	"bytes"
=======
>>>>>>> 2c85119 (fixed conflicts)
=======
	"bytes"
>>>>>>> 62042f0 (resolved conflicts)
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
<<<<<<< HEAD
<<<<<<< HEAD
=======
>>>>>>> 62042f0 (resolved conflicts)

func TestAcceptanceErrors(t *testing.T) {
	errorCases := []struct {
		name string
		args []string
	}{
		{"no args", []string{}},
		{"wrong trains", []string{"../data/1_test.txt", "bond_square", "space_port", "abc"}},
		{"negative number of trains", []string{"../data/1_test.txt", "bond_square", "space_port", "-10"}},
		{"too few args", []string{"../data/1_test.txt", "bond_square", "space_port"}},
		{"too many args", []string{"../data/1_test.txt", "bond_square", "space_port", "4", "as"}},
		{"same start end", []string{"../data/1_test.txt", "bond_square", "bond_square", "4"}},
		{"start not exist", []string{"../data/1_test.txt", "nonexistent", "space_port", "4"}},
		{"end not exist", []string{"../data/1_test.txt", "bond_square", "nonexistent", "4"}},
		{"end not exist", []string{"../data/error_nopath.txt", "start", "isolated", "4"}},
		{"negative coordinates", []string{"../data/error_neg_coords.txt", "bond_square", "space_port", "4"}},
		{"same coordinates", []string{"../data/error_neg_coords.txt", "bond_square", "space_port", "4"}},
		{"station not exist", []string{"../data/error_statioon_not_exist.txt", "bond_square", "space_port", "4"}},
		{"names are duplicated", []string{"../data/error_dupl_names.txt", "bond_square", "space_port", "4"}},
		{"names are invalid", []string{"../data/error_invalid_names.txt", "bond_square", "space_port", "4"}},
		{"the map does not contain a stations: section", []string{"../data/error_no_station_word.txt", "bond_square", "space_port", "4"}},
		{"the map does not contain a connections: section", []string{"../data/error_no_connection_word.txt", "bond_square", "space_port", "4"}},
		{"num of trains > 10 000", []string{"../data/1_test.txt", "bond_square", "space_port", "10001"}},
	}
	for _, tc := range errorCases {
		t.Run(tc.name, func(tt *testing.T) {
			cmd := exec.Command("../pathfinder_test_binary", tc.args...)

			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			tt.Logf("%s", stderr.String())
			err := cmd.Run()
			if err == nil {
				tt.Errorf("expected non-zero exit code but program succeeded")
			}
			if !strings.Contains(stderr.String(), "Error:") {
				tt.Errorf("expected error, but got: %v", stderr.String())
			}
		})
	}
}
<<<<<<< HEAD
=======
>>>>>>> 2c85119 (fixed conflicts)
=======
>>>>>>> 62042f0 (resolved conflicts)
