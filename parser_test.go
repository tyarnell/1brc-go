package brc

import (
	"bytes"
	"fmt"
	"maps"
	"math/rand/v2"
	"os"
	"strings"
	"testing"

	"brc-go/internal/station"
)

func TestProcessMeasurementsAtEveryReadSplit(t *testing.T) {
	long := strings.Repeat("é", 50) // 100 bytes, the maximum 1BRC station length.
	prefix := strings.Repeat("a", 32)
	input := []byte("Å;9.9\n" + long + ";-99.9\n" + prefix + "x;10.0\n" +
		prefix + "y;-0.1\n" + long + ";99.9\nÅ;-0.0")
	want := map[string]station.Stats{
		"Å":          {Count: 2, Min: 0, Max: 99, Sum: 99},
		long:         {Count: 2, Min: -999, Max: 999, Sum: 0},
		prefix + "x": {Count: 1, Min: 100, Max: 100, Sum: 100},
		prefix + "y": {Count: 1, Min: -1, Max: -1, Sum: -1},
	}

	for split := 0; split <= len(input); split++ {
		table := station.NewTable(16)
		consumed, err := processMeasurements(input[:split:split], table, false)
		if err != nil {
			t.Fatalf("split %d: %v", split, err)
		}
		if wantConsumed := bytes.LastIndexByte(input[:split], '\n') + 1; consumed != wantConsumed {
			t.Fatalf("split %d: consumed %d bytes, want %d", split, consumed, wantConsumed)
		}
		n, err := processMeasurements(input[consumed:], table, true)
		if err != nil || n != len(input)-consumed {
			t.Fatalf("split %d: final parse consumed %d bytes, want %d, error %v", split, n, len(input)-consumed, err)
		}
		if got := maps.Collect(table.All()); !maps.Equal(got, want) {
			t.Fatalf("split %d: got %+v, want %+v", split, got, want)
		}
	}
}

func TestProcessMeasurementsRejectsMalformedRows(t *testing.T) {
	for _, row := range []string{"no semicolon", "A;", "A;x.0", "A;1.x", "B;12x3", "C;-12.!", "D;100.0"} {
		for _, tail := range []string{"", "\n" + strings.Repeat("ok;0.0\n", 32)} {
			input := []byte("ok;1.0\n" + row + tail)
			if _, err := processMeasurements(input, station.NewTable(16), true); err == nil {
				t.Errorf("accepted malformed row %q (followed by %d bytes)", row, len(tail))
			}
		}
	}
}

// BenchmarkProcessMeasurements measures steady-state single-worker parsing
// and station updates. Fixture generation and first-key insertions are untimed.
func BenchmarkProcessMeasurements(b *testing.B) {
	cities, err := os.ReadFile("data/weather_stations.csv")
	if err != nil {
		b.Fatal(err)
	}
	var stations []string
	for line := range strings.SplitSeq(string(cities), "\n") {
		name, _, ok := strings.Cut(line, ";")
		if ok && !strings.HasPrefix(line, "#") {
			stations = append(stations, name)
		}
	}
	random := rand.New(rand.NewPCG(1, 2))
	var sample [10_000]string
	for i := range sample {
		sample[i] = stations[random.IntN(len(stations))]
	}
	var temperatures [1999]string // -99.9 through 99.9 in tenths.
	for i := range temperatures {
		temperatures[i] = fmt.Sprintf("%.1f\n", float64(i-999)/10)
	}
	var input []byte
	for range 1 << 16 {
		input = append(input, sample[random.IntN(len(sample))]...)
		input = append(input, ';')
		input = append(input, temperatures[random.IntN(len(temperatures))]...)
	}
	table := station.NewTable(hashTableSize)
	if _, err := processMeasurements(input, table, true); err != nil {
		b.Fatal(err)
	}
	b.SetBytes(int64(len(input)))
	b.ReportAllocs()
	for b.Loop() {
		n, err := processMeasurements(input, table, true)
		if err != nil || n != len(input) {
			b.Fatalf("processed %d of %d bytes: %v", n, len(input), err)
		}
	}
}
