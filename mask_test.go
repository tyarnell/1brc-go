//go:build goexperiment.simd && (arm64 || amd64)

package brc

import (
	"math/rand/v2"
	"testing"
)

func TestDelimiterMask(t *testing.T) {
	if !supportsSIMD() {
		t.Skip("vector instructions unavailable on this CPU")
	}
	var storage [2 * blockSize]byte
	for lane := range blockSize {
		for _, delimiter := range []byte{';', '\n'} {
			storage[lane] = delimiter
			got := delimiterMask(storage[:blockSize])
			want := uint64(1) << lane
			if got != want {
				t.Fatalf("lane %d, delimiter %q: got %#016x, want %#016x", lane, delimiter, got, want)
			}
			storage[lane] = 0
		}
	}

	random := rand.New(rand.NewPCG(3, 4))
	for offset := range blockSize {
		block := storage[offset : offset+blockSize]
		for trial := range 32 {
			var want uint64
			for lane := range block {
				switch trial {
				case 0:
					block[lane] = 0xff
				case 1:
					block[lane] = ';'
				default:
					pattern := [...]byte{';', '\n', ':', 0x0b, 0, 0xff}
					block[lane] = pattern[random.IntN(len(pattern))]
				}
				if block[lane] == ';' || block[lane] == '\n' {
					want |= uint64(1) << lane
				}
			}
			if got := delimiterMask(block); got != want {
				t.Fatalf("offset %d trial %d: got %#016x, want %#016x", offset, trial, got, want)
			}
		}
	}
}
