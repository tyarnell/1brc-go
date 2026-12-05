// Package generator writes random weather measurements in 1BRC format.
package generator

import (
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"strings"
	"sync"
	"time"
)

// Generate samples stations from stationsPath, writes rows measurements to
// outputPath, and reports estimated size, progress, and elapsed time to progress.
func Generate(stationsPath, outputPath string, rows, workers int, progress io.Writer) error {
	if rows <= 0 || workers <= 0 {
		return errors.New("rows and workers must be positive")
	}
	names, err := readStationNames(stationsPath)
	if err != nil {
		return fmt.Errorf("Error reading weather station names: %w", err)
	}
	fmt.Fprintln(progress, estimateFileSize(names, rows))
	if err := writeMeasurements(names, outputPath, rows, workers, progress); err != nil {
		return fmt.Errorf("Error building test data: %w", err)
	}
	return nil
}

// Each bin spans 0.05 degrees. Its midpoint rounds to the same tenth as
// every interior value, preserving the half-weight endpoints and signed zero.
const temperatureBins = 3996
const stationChoices = 10000

const rowsPerBatch = 16384

type batch struct {
	rows int
	data []byte
}

// The high 16 bits select a station. Reject unused low-bit values to give
// every temperature bin the same number of possible draws.
func randomMeasurement() uint32 {
	const packedRange = uint32(stationChoices) << 16
	const validLow = temperatureBins << 4
	for {
		value := rand.Uint32N(packedRange)
		if uint16(value) < validLow {
			return value
		}
	}
}

func writeMeasurements(stationNames []string, outputPath string, numRows, workers int, progress io.Writer) error {
	start := time.Now()
	if len(stationNames) == 0 {
		return errors.New("no weather stations found")
	}
	var stations [stationChoices]string
	for i := range stations {
		stations[i] = stationNames[rand.IntN(len(stationNames))] + ";"
	}
	var temperatures [temperatureBins]string
	for i := range temperatures {
		temperatures[i] = fmt.Sprintf("%.1f\n", (float64(i)-1997.5)/20)
	}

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
	lastPercent := 0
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
		if percent != lastPercent {
			lastPercent = percent
			fmt.Fprintf(progress, "\r[%-50s] %d%%", strings.Repeat("=", percent/2), percent)
		}
	}
	if err := file.Close(); err != nil {
		return err
	}
	fmt.Fprintln(progress)
	elapsed := time.Since(start).Seconds()
	stat, err := os.Stat(outputPath)
	if err != nil {
		return err
	}
	humanFileSize := convertBytes(float64(stat.Size()))
	fmt.Fprintf(progress, "Test data successfully written to %s\n", outputPath)
	fmt.Fprintf(progress, "Actual file size:  %s\n", humanFileSize)
	fmt.Fprintf(progress, "Elapsed time: %s\n", formatElapsedTime(elapsed))
	return nil
}
