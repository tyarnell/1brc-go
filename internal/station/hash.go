package station

import (
	"encoding/binary"
	"math/bits"
)

// Together with the length, these two words identify a station of up to 16
// bytes exactly. Longer names use them as a quick check before byte comparison.
type stationWords struct {
	first, last uint64
}

func readStationWords(data []byte, length int) stationWords {
	if length >= 8 {
		return stationWords{
			first: binary.LittleEndian.Uint64(data),
			last:  binary.LittleEndian.Uint64(data[length-8:]),
		}
	}
	if len(data) >= 8 {
		// The caller can pass the rest of the measurement buffer. Discard
		// the delimiter and temperature bytes from this bounded load.
		mask := uint64(1)<<(8*length) - 1
		return stationWords{first: binary.LittleEndian.Uint64(data) & mask}
	}
	var word [8]byte
	copy(word[:], data[:length])
	return stationWords{first: binary.LittleEndian.Uint64(word[:])}
}

func (words stationWords) hash(key []byte) uint64 {
	const prime1 = 0x9e3779b185ebca87
	const prime2 = 0x27d4eb2f165667c5
	h := words.first*prime1 + words.last*prime2 + uint64(len(key))
	// The final interior load can overlap the last word. Every byte
	// contributes even when long names share a prefix and suffix.
	for pos := 8; pos < len(key)-8; pos += 8 {
		h = bits.RotateLeft64(h, 31) ^ binary.LittleEndian.Uint64(key[pos:])*prime1
	}
	// Fold high bytes into the bucket index. Station IDs that differ only
	// in their last digit would otherwise start in the same probe chain.
	h ^= h >> 32
	return bits.RotateLeft64(h*prime1, 25)
}
