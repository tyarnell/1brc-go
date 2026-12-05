//go:build goexperiment.simd

package brc

import "simd/archsimd"

func supportsSIMD() bool { return true } // NEON is part of Go's arm64 baseline.

var bitWeights = [16]byte{1, 2, 4, 8, 16, 32, 64, 128, 1, 2, 4, 8, 16, 32, 64, 128}

// delimiterMask returns one bit per input byte, with byte 0 in the low bit.
func delimiterMask(block []byte) uint64 {
	_ = block[blockSize-1]
	semicolon := archsimd.BroadcastUint8x16(';')
	newline := archsimd.BroadcastUint8x16('\n')
	// Give each matching byte its bit within the output octet.
	weights := archsimd.LoadUint8x16(bitWeights[:])
	weighted := func(data []byte) archsimd.Uint16x8 {
		v := archsimd.LoadUint8x16(data)
		matches := v.Equal(semicolon).Or(v.Equal(newline))
		return weights.Masked(matches).ReshapeToUint16s()
	}
	a := weighted(block[:16])
	b := weighted(block[16:32])
	c := weighted(block[32:48])
	d := weighted(block[48:64])

	// Pairwise addition packs each eight input bytes into one halfword.
	// Even-position bits accumulate in its low byte, odd-position bits in its high byte.
	lanes := a.ConcatAddPairs(b).ConcatAddPairs(c.ConcatAddPairs(d)).ReshapeToUint8s()
	packed := lanes.ConcatEven(lanes).Or(lanes.ConcatOdd(lanes))
	return packed.ReshapeToUint64s().GetElem(0)
}
