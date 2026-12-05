// Package brc computes per-station temperature statistics for the One Billion Row Challenge.
package brc

import (
	"os"

	"brc-go/internal/station"
)

// ProcessFile reads station measurements from inputPath using the given number
// of workers and writes the sorted min/mean/max results to outputPath.
// Workers must be positive. The output is created after aggregation succeeds.
func ProcessFile(inputPath, outputPath string, workers int) error {
	input, err := os.Open(inputPath)
	if err != nil {
		return err
	}
	defer input.Close()

	table, err := aggregate(input, workers)
	if err != nil {
		return err
	}

	output, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	if err := writeResults(output, table); err != nil {
		output.Close()
		return err
	}
	return output.Close()
}

func aggregate(file *os.File, workers int) (*station.Table, error) {
	chunks, err := splitFileIntoChunks(file, workers)
	if err != nil {
		return nil, err
	}

	type result struct {
		table *station.Table
		err   error
	}
	results := make(chan result, len(chunks))
	for _, chunk := range chunks {
		go func() {
			table, err := processChunk(chunk)
			results <- result{table: table, err: err}
		}()
	}

	merged := station.NewTable(hashTableSize)
	var firstError error
	for range chunks {
		result := <-results
		if firstError != nil {
			continue
		}
		if result.err != nil {
			firstError = result.err
			continue
		}
		merged.Merge(result.table)
	}
	if firstError != nil {
		return nil, firstError
	}
	return merged, nil
}
