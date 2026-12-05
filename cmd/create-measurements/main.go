package main

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"

	"brc-go/internal/generator"
)

func checkArgs(args []string) (int, int, error) {
	if len(args) < 1 || len(args) > 2 {
		return 0, 0, errors.New("Usage: create-measurements <rows> [workers]")
	}
	numRowsStr := strings.ReplaceAll(args[0], "_", "")
	numRows, err := strconv.Atoi(numRowsStr)
	if err != nil || numRows <= 0 {
		return 0, 0, errors.New("Argument must be a positive integer")
	}
	workers := min(8, runtime.GOMAXPROCS(0))
	if len(args) == 2 {
		workers, err = strconv.Atoi(args[1])
		if err != nil || workers <= 0 {
			return 0, 0, errors.New("worker count must be a positive integer")
		}
	}
	return numRows, workers, nil
}

func main() {
	numRows, workers, err := checkArgs(os.Args[1:])
	if err == nil {
		err = generator.Generate("data/weather_stations.csv", "data/measurements.txt", numRows, workers, os.Stdout)
	}
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	fmt.Println("Test data build complete.")
}
