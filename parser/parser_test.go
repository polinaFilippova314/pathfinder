package parser

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestReadDataParsesStationsAndConnections(t *testing.T) {
	path := writeParserTestFile(t, "network.txt", `# ignored before sections
stations:
a,0,0 # start station
b,1,1

connections:
a-b # only route
`)

	got, err := ReadData(path)
	if err != nil {
		t.Fatalf("ReadData() error = %v, want nil", err)
	}

	want := [][]byte{
		[]byte("a,0,0 \nb,1,1\n"),
		[]byte("a-b \n"),
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ReadData() = %#v, want %#v", got, want)
	}
}

func TestReadDataReturnsOpenErrorForMissingFile(t *testing.T) {
	_, err := ReadData(filepath.Join(t.TempDir(), "missing.txt"))
	if err == nil {
		t.Fatal("ReadData() error = nil, want open error")
	}
}

func TestReadDataReturnsEmptySectionsWhenNoHeadersExist(t *testing.T) {
	path := writeParserTestFile(t, "no_headers.txt", "a,0,0\na-b\n")

	got, err := ReadData(path)
	if err != nil {
		t.Fatalf("ReadData() error = %v, want nil", err)
	}

	want := [][]byte{nil, nil}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ReadData() = %#v, want %#v", got, want)
	}
}

func TestReadDataRejectsTooLongStationLine(t *testing.T) {
	path := writeParserTestFile(t, "long_station.txt", "stations:\n"+strings.Repeat("a", 1001)+"\nconnections:\na-b\n")

	_, err := ReadData(path)
	if err == nil || !strings.Contains(err.Error(), "Too long station line") {
		t.Fatalf("ReadData() error = %v, want too-long station error", err)
	}
}

func TestReadDataRejectsTooLongConnectionLine(t *testing.T) {
	path := writeParserTestFile(t, "long_connection.txt", "stations:\na,0,0\nconnections:\n"+strings.Repeat("a", 1001)+"\n")

	_, err := ReadData(path)
	if err == nil || !strings.Contains(err.Error(), "Too long connection line") {
		t.Fatalf("ReadData() error = %v, want too-long connection error", err)
	}
}

func writeParserTestFile(t *testing.T, name string, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}
	return path
}
