//go:build goexperiment.simd

package brc

import "simd/archsimd"

func supportsSIMD() bool { return archsimd.X86.AVX2() }

// delimiterMask returns one bit per input byte, with byte 0 in the low bit.
// The caller checks supportsSIMD before entering the block loop.
func delimiterMask(block []byte) uint64 {
	_ = block[blockSize-1]
	semicolon := archsimd.BroadcastUint8x32(';')
	newline := archsimd.BroadcastUint8x32('\n')
	lo := archsimd.LoadUint8x32(block[:32])
	hi := archsimd.LoadUint8x32(block[32:64])
	loMask := lo.Equal(semicolon).Or(lo.Equal(newline)).ToBits()
	hiMask := hi.Equal(semicolon).Or(hi.Equal(newline)).ToBits()
	return uint64(loMask) | uint64(hiMask)<<32
}
