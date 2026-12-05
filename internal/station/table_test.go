package station

import (
	"bytes"
	"fmt"
	"maps"
	"testing"
)

func TestTable(t *testing.T) {
	ht := NewTable(1024)

	t.Run("Insert and Retrieve", func(t *testing.T) {
		key := []byte("StationA")
		temp := int32(250)

		ht.Add(key, len(key), temp)

		entries := maps.Collect(ht.All())
		found := false
		for station, stats := range entries {
			if station == "StationA" {
				found = true
				if stats.Count != 1 || stats.Min != temp || stats.Max != temp || stats.Sum != int64(temp) {
					t.Errorf("Stats mismatch: got %+v", stats)
				}
				break
			}
		}
		if !found {
			t.Errorf("Entry for StationA not found")
		}
	})

	t.Run("Update Existing Entry", func(t *testing.T) {
		key := []byte("StationA")
		temp := int32(300)

		ht.Add(key, len(key), temp)

		entries := maps.Collect(ht.All())
		for station, stats := range entries {
			if station == "StationA" {
				if stats.Count != 2 || stats.Min != 250 || stats.Max != temp || stats.Sum != 550 {
					t.Errorf("Stats mismatch after update: got %+v", stats)
				}
				break
			}
		}
		if ht.Len() != 1 {
			t.Errorf("Len() = %d, want 1 station", ht.Len())
		}
	})

	t.Run("Merge Aggregates Statistics", func(t *testing.T) {
		other := NewTable(1024)
		other.Add([]byte("StationA"), len("StationA"), 100)
		other.Add([]byte("StationB"), len("StationB"), -50)

		ht.Merge(other)

		if got := ht.Get([]byte("StationA")); got != (Stats{Count: 3, Min: 100, Max: 300, Sum: 650}) {
			t.Errorf("merged StationA stats = %+v", got)
		}
		if got := ht.Get([]byte("StationB")); got != (Stats{Count: 1, Min: -50, Max: -50, Sum: -50}) {
			t.Errorf("merged StationB stats = %+v", got)
		}
		if ht.Len() != 2 {
			t.Errorf("Len() = %d, want 2 stations", ht.Len())
		}
	})

	t.Run("Merge Billion Row Statistics", func(t *testing.T) {
		key := []byte("StationC")
		words := readStationWords(key, len(key))
		h := words.hash(key)
		left := NewTable(1024)
		left.addStats(key, words, h, Stats{Count: 500_000_000, Min: -999, Max: 998, Sum: 499_000_000_000})
		right := NewTable(1024)
		right.addStats(key, words, h, Stats{Count: 500_000_000, Min: -998, Max: 999, Sum: 500_000_000_000})

		left.Merge(right)

		want := Stats{Count: 1_000_000_000, Min: -999, Max: 999, Sum: 999_000_000_000}
		if got := left.Get(key); got != want {
			t.Errorf("merged billion-row stats = %+v, want %+v", got, want)
		}
	})
}

func TestTableGrowthAndKeyOwnership(t *testing.T) {
	table := NewTable(1)
	table.Add(nil, 0, -1)
	want := map[string]Stats{"": {Count: 1, Min: -1, Max: -1, Sum: -1}}
	for n := 1; n <= 100; n++ {
		// Trailing zeroes distinguish names whose loaded words can match.
		key := append([]byte("a"), make([]byte, n-1)...)
		line := append(bytes.Clone(key), ";1.0"...)
		table.Add(line, n, int32(n))
		want[string(key)] = Stats{Count: 1, Min: int32(n), Max: int32(n), Sum: int64(n)}
		clear(line)
	}
	if got := maps.Collect(table.All()); !maps.Equal(got, want) {
		t.Fatalf("after growing, got %d distinct entries, want %d with original keys and stats", len(got), len(want))
	}
	for key, stats := range want {
		if got := table.Get([]byte(key)); got != stats {
			t.Errorf("Get(%q) = %+v, want %+v", key, got, stats)
		}
	}
	if got := table.Get([]byte("missing")); got != (Stats{}) {
		t.Errorf("Get(missing) = %+v", got)
	}
}

func TestLongKeysWithCollidingAffixes(t *testing.T) {
	// Both names enter the same probe chain and have identical cached words.
	table := NewTable(16)
	var buckets [16][]byte
	var first, second []byte
	for i := range 100 {
		key := []byte(fmt.Sprintf("prefix--%02d--suffix", i))
		h := readStationWords(key, len(key)).hash(key)
		index := h & 15
		if candidate := buckets[index]; candidate != nil && readStationWords(candidate, len(candidate)).hash(candidate) != h {
			first, second = candidate, key
			break
		}
		buckets[index] = key
	}
	if second == nil {
		t.Fatal("expected a pair of distinct interior hashes in the same bucket")
	}
	for _, key := range [][]byte{first, second, first} {
		table.Add(key, len(key), 10)
	}
	if got := table.Get(first); got.Count != 2 {
		t.Fatalf("first count = %d, want 2", got.Count)
	}
	if got := table.Get(second); got.Count != 1 {
		t.Fatalf("second count = %d, want 1", got.Count)
	}
}
