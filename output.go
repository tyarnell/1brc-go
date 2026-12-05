package brc

import (
	"bufio"
	"fmt"
	"io"
	"slices"
	"unicode/utf16"

	"brc-go/internal/station"
)

func roundedMean(sum, count int64) int64 {
	quotient, remainder := sum/count, sum%count
	if remainder >= 0 {
		if 2*remainder >= count {
			quotient++
		}
	} else if -2*remainder > count {
		quotient--
	}
	return quotient
}

func writeResults(writer io.Writer, table *station.Table) error {
	type stationResult struct {
		name  string
		utf16 []uint16
		stats station.Stats
	}
	stations := make([]stationResult, 0, table.Len())
	for name, stats := range table.All() {
		stations = append(stations, stationResult{name: name, utf16: utf16.Encode([]rune(name)), stats: stats})
	}
	slices.SortFunc(stations, func(a, b stationResult) int {
		return slices.Compare(a.utf16, b.utf16)
	})

	buffer := bufio.NewWriter(writer)
	if _, err := fmt.Fprint(buffer, "{"); err != nil {
		return err
	}
	for i, station := range stations {
		if i > 0 {
			if _, err := fmt.Fprint(buffer, ", "); err != nil {
				return err
			}
		}
		stats := station.stats
		if _, err := fmt.Fprintf(buffer, "%s=%.1f/%.1f/%.1f",
			station.name,
			float64(stats.Min)/10,
			float64(roundedMean(stats.Sum, stats.Count))/10,
			float64(stats.Max)/10,
		); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintln(buffer, "}"); err != nil {
		return err
	}
	return buffer.Flush()
}
