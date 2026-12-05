package main

import (
	"bufio"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"runtime"
	"simd"
	"strconv"
	"strings"
	"sync"
	"time"
)

func checkArgs() (int, int, error) {
	if len(os.Args) < 2 || len(os.Args) > 3 {
		return 0, 0, errors.New("Usage: create-measurements <rows> [workers]")
	}
	numRowsStr := strings.ReplaceAll(os.Args[1], "_", "")
	numRows, err := strconv.Atoi(numRowsStr)
	if err != nil || numRows <= 0 {
		return 0, 0, errors.New("Argument must be a positive integer")
	}
	workers := min(8, runtime.GOMAXPROCS(0))
	if len(os.Args) == 3 {
		workers, err = strconv.Atoi(os.Args[2])
		if err != nil || workers <= 0 {
			return 0, 0, errors.New("worker count must be a positive integer")
		}
	}
	return numRows, workers, nil
}

func buildWeatherStationNameList() ([]string, error) {
	file, err := os.Open("data/weather_stations.csv")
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

func convertBytes(num float64) string {
	units := []string{"bytes", "KiB", "MiB", "GiB"}
	for _, unit := range units {
		if num < 1024.0 {
			return fmt.Sprintf("%3.1f %s", num, unit)
		}
		num /= 1024.0
	}
	return fmt.Sprintf("%3.1f GiB", num)
}

func formatElapsedTime(seconds float64) string {
	if seconds < 60 {
		return fmt.Sprintf("%.3f seconds", seconds)
	} else if seconds < 3600 {
		m := int(seconds) / 60
		s := int(seconds) % 60
		return fmt.Sprintf("%d minutes %d seconds", m, s)
	} else {
		h := int(seconds) / 3600
		rem := int(seconds) % 3600
		m := rem / 60
		s := rem % 60
		if m == 0 {
			return fmt.Sprintf("%d hours %d seconds", h, s)
		}
		return fmt.Sprintf("%d hours %d minutes %d seconds", h, m, s)
	}
}

func estimateFileSize(stationNames []string, numRows int) string {
	totalNameBytes := 0
	for _, s := range stationNames {
		totalNameBytes += len([]byte(s))
	}
	avgNameBytes := float64(totalNameBytes) / float64(len(stationNames))
	avgTempBytes := 4.400200100050025
	avgLineLength := avgNameBytes + avgTempBytes + 2
	humanFileSize := convertBytes(float64(numRows) * avgLineLength)
	return fmt.Sprintf("Estimated max file size is:  %s.", humanFileSize)
}

// Each bin spans 0.05 degrees. Its midpoint rounds to the same tenth as
// every interior value, preserving the half-weight endpoints and signed zero.
const temperatureBins = 3996

const rowsPerBatch = 16384

type batch struct {
	rows int
	data []byte
}

func generateBatches(stations *[10000]string, temperatures *[temperatureBins]string, jobs <-chan batch, ready chan<- batch) {
	// The upper 16 bits select a station. Accept an equal number of low-bit
	// patterns for each temperature bin so both choices are uniform.
	const packedRange = uint32(len(stations)) << 16
	const validLow = temperatureBins << 4
	lowHalf := simd.BroadcastUint32s(0xffff)
	lanes := lowHalf.Len()
	random := make([]uint32, lanes)
	stationIndices := make([]uint32, lanes)
	tempIndices := make([]uint32, lanes)
	for chunk := range jobs {
		for remaining := chunk.rows; remaining > 0; {
			count := min(lanes, remaining)
			for i := range random[:count] {
				v := rand.Uint32N(packedRange)
				for uint16(v) >= validLow {
					v = rand.Uint32N(packedRange)
				}
				random[i] = v
			}
			values := simd.LoadUint32s(random)
			values.ShiftAllRight(16).Store(stationIndices)
			values.And(lowHalf).ShiftAllRight(4).Store(tempIndices)
			for i := range count {
				chunk.data = append(chunk.data, stations[stationIndices[i]]...)
				chunk.data = append(chunk.data, temperatures[tempIndices[i]]...)
			}
			remaining -= count
		}
		ready <- chunk
	}
}

func buildTestData(stationNames []string, numRows, workers int) error {
	start := time.Now()
	if len(stationNames) == 0 {
		return errors.New("no weather stations found")
	}
	var stations [10000]string
	for i := range stations {
		stations[i] = stationNames[rand.IntN(len(stationNames))] + ";"
	}
	var temperatures [temperatureBins]string
	for i := range temperatures {
		temperatures[i] = fmt.Sprintf("%.1f\n", (float64(i)-1997.5)/20)
	}

	outputPath := "data/measurements.txt"
	file, err := os.Create(outputPath)
	if err != nil {
		return err
	}

	workers = min(workers, 1+(numRows-1)/rowsPerBatch)
	jobs := make(chan batch, workers)
	ready := make(chan batch, workers)
	var group sync.WaitGroup
	for range workers {
		group.Go(func() { generateBatches(&stations, &temperatures, jobs, ready) })
	}
	defer func() {
		close(jobs)
		group.Wait()
	}()

	// Each outstanding batch owns one buffer. Reuse it after its write completes.
	remaining := numRows
	queue := func(buf []byte) {
		rows := min(remaining, rowsPerBatch)
		jobs <- batch{rows: rows, data: buf[:0]}
		remaining -= rows
	}
	for range workers {
		queue(make([]byte, 0, 16*rowsPerBatch))
	}
	progress := 0
	for written := 0; written < numRows; {
		chunk := <-ready
		if _, err := file.Write(chunk.data); err != nil {
			file.Close()
			return err
		}
		if remaining > 0 {
			queue(chunk.data)
		}
		written += chunk.rows
		percent := int(float64(written) / float64(numRows) * 100)
		if percent != progress {
			progress = percent
			fmt.Printf("\r[%-50s] %d%%", strings.Repeat("=", progress/2), progress)
		}
	}
	if err := file.Close(); err != nil {
		return err
	}
	fmt.Println()
	elapsed := time.Since(start).Seconds()
	stat, err := os.Stat(outputPath)
	if err != nil {
		return err
	}
	humanFileSize := convertBytes(float64(stat.Size()))
	fmt.Println("Test data successfully written to data/measurements.txt")
	fmt.Printf("Actual file size:  %s\n", humanFileSize)
	fmt.Printf("Elapsed time: %s\n", formatElapsedTime(elapsed))
	return nil
}

func main() {
	numRows, workers, err := checkArgs()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	stationNames, err := buildWeatherStationNameList()
	if err != nil {
		fmt.Println("Error reading weather station names:", err)
		os.Exit(1)
	}
	fmt.Println(estimateFileSize(stationNames, numRows))
	err = buildTestData(stationNames, numRows, workers)
	if err != nil {
		fmt.Println("Error building test data:", err)
		os.Exit(1)
	}
	fmt.Println("Test data build complete.")
}
