//go:build !arm64 || !goexperiment.simd

package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math/bits"
)

func scanStation(data []byte, start int) (int, uint64, bool, error) {
	const (
		semicolon = 0x3b3b3b3b3b3b3b3b
		newline   = 0x0a0a0a0a0a0a0a0a
		ones      = 0x0101010101010101
		highBits  = 0x8080808080808080
	)

	position := start
	hash := uint64(stationHashSeed)
	for position+8 <= len(data) {
		word := binary.LittleEndian.Uint64(data[position:])
		semicolonXor := word ^ semicolon
		newlineXor := word ^ newline
		matches := ((semicolonXor - ones) & ^semicolonXor & highBits) |
			((newlineXor - ones) & ^newlineXor & highBits)
		if matches != 0 {
			offset := bits.TrailingZeros64(matches) / 8
			end := position + offset
			if data[end] == '\n' {
				return 0, 0, false, fmt.Errorf("missing temperature for station %q", data[start:end])
			}
			if offset > 0 {
				mask := uint64(1)<<(offset*8) - 1
				hash = mixStationHash(hash, word&mask)
			}
			return end, finishStationHash(hash, end-start), true, nil
		}
		hash = mixStationHash(hash, word)
		position += 8
	}

	var tail uint64
	tailLength := 0
	for position < len(data) {
		switch data[position] {
		case ';':
			if tailLength > 0 {
				hash = mixStationHash(hash, tail)
			}
			return position, finishStationHash(hash, position-start), true, nil
		case '\n':
			return 0, 0, false, fmt.Errorf("missing temperature for station %q", data[start:position])
		default:
			tail |= uint64(data[position]) << (8 * tailLength)
			tailLength++
			position++
		}
	}
	return position, 0, false, nil
}

const stationHashSeed = 0x9e3779b185ebca87

func mixStationHash(hash, word uint64) uint64 {
	hash ^= word * 0xc2b2ae3d27d4eb4f
	hash = bits.RotateLeft64(hash, 31)
	return hash*0x9e3779b185ebca87 + 0x165667b19e3779f9
}

func finishStationHash(hash uint64, length int) uint64 {
	hash ^= uint64(length) * 0x27d4eb2f165667c5
	hash ^= hash >> 33
	hash *= 0xff51afd7ed558ccd
	hash ^= hash >> 33
	return hash
}

func hash(key []byte) uint64 {
	hash := uint64(stationHashSeed)
	length := len(key)
	for len(key) >= 8 {
		hash = mixStationHash(hash, binary.LittleEndian.Uint64(key))
		key = key[8:]
	}
	if len(key) > 0 {
		var tail uint64
		for i, char := range key {
			tail |= uint64(char) << (8 * i)
		}
		hash = mixStationHash(hash, tail)
	}
	return finishStationHash(hash, length)
}

func processBlocks([]byte, *HashTable) int { return 0 }

// The portable scanner hashes during the scan and compares stored names directly.
type cachedKey struct{}

func cacheKey([]byte) cachedKey                          { return cachedKey{} }
func (slot *entry) matches(key []byte, _ cachedKey) bool { return bytes.Equal(slot.key, key) }
