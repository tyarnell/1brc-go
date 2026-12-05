// Package station aggregates temperature measurements by station name.
package station

import (
	"bytes"
	"iter"
)

// Stats holds temperatures in tenths of a degree.
type Stats struct {
	Count    int64
	Min, Max int32
	Sum      int64
}

type entry struct {
	words stationWords
	key   []byte
	stats Stats
}

// Table owns its station names. Each worker can build its own table and merge it later.
type Table struct {
	size  int
	table []entry
}

// NewTable creates an empty table with a positive power-of-two initial capacity.
func NewTable(size int) *Table {
	if size <= 0 || size&(size-1) != 0 {
		panic("hash table size must be a positive power of two")
	}
	return &Table{table: make([]entry, size)}
}

// Add records temp for the station named by data[:nameLen]. The caller may
// pass the remaining input buffer and reuse it immediately after Add returns.
func (ht *Table) Add(data []byte, nameLen int, temp int32) {
	key := data[:nameLen]
	words := readStationWords(data, nameLen)
	stats := Stats{Count: 1, Min: temp, Max: temp, Sum: int64(temp)}
	ht.addStats(key, words, words.hash(key), stats)
}

// find returns the matching entry or the empty slot where it belongs.
// Insertion always leaves at least one slot empty, so a miss terminates.
func (ht *Table) find(key []byte, words stationWords, h uint64) *entry {
	mask := uint64(len(ht.table) - 1)
	for index := h & mask; ; index = (index + 1) & mask {
		slot := &ht.table[index]
		if slot.key == nil || (slot.words == words && len(slot.key) == len(key) &&
			(len(key) <= 16 || bytes.Equal(slot.key, key))) {
			return slot
		}
	}
}

func (ht *Table) addStats(key []byte, words stationWords, h uint64, stats Stats) {
	slot := ht.find(key, words, h)
	if slot.key == nil {
		if ht.size+1 > len(ht.table)-max(1, len(ht.table)/8) {
			ht.grow()
			slot = ht.find(key, words, h)
		}
		owned := make([]byte, len(key))
		copy(owned, key)
		*slot = entry{words: words, key: owned, stats: stats}
		ht.size++
		return
	}
	current := &slot.stats
	current.Count += stats.Count
	current.Sum += stats.Sum
	current.Min = min(current.Min, stats.Min)
	current.Max = max(current.Max, stats.Max)
}

func (ht *Table) grow() {
	old := ht.table
	ht.table = make([]entry, len(old)*2)
	for i := range old {
		e := &old[i]
		if e.key != nil {
			*ht.find(e.key, e.words, e.words.hash(e.key)) = *e
		}
	}
}

// Merge combines the other table's counts, sums, and extrema into this table.
func (ht *Table) Merge(other *Table) {
	for i := range other.table {
		e := &other.table[i]
		if e.key != nil {
			ht.addStats(e.key, e.words, e.words.hash(e.key), e.stats)
		}
	}
}

// Get returns the station's statistics or zero if its name is absent.
func (ht *Table) Get(key []byte) Stats {
	words := readStationWords(key, len(key))
	return ht.find(key, words, words.hash(key)).stats
}

// All yields station names and statistics in unspecified order.
func (ht *Table) All() iter.Seq2[string, Stats] {
	return func(yield func(string, Stats) bool) {
		for _, entry := range ht.table {
			if entry.key != nil && !yield(string(entry.key), entry.stats) {
				return
			}
		}
	}
}

// Len returns the number of distinct stations in the table.
func (ht *Table) Len() int {
	return ht.size
}
