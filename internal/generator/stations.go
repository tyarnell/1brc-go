package generator

import (
	"bufio"
	"os"
	"strings"
)

func readStationNames(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	stationSet := make(map[string]struct{})
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.Contains(line, "#") {
			continue
		}
		name, _, _ := strings.Cut(line, ";")
		stationSet[name] = struct{}{}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	stationNames := make([]string, 0, len(stationSet))
	for name := range stationSet {
		stationNames = append(stationNames, name)
	}
	return stationNames, nil
}
