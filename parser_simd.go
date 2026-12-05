//go:build goexperiment.simd && (arm64 || amd64)

package brc

import (
	"math/bits"

	"brc-go/internal/station"
)

const blockSize = 64 // one bit per input byte in the delimiter mask

func processMeasurements(data []byte, table *station.Table, final bool) (int, error) {
	if !supportsSIMD() {
		return processScalar(data, 0, table, final)
	}

	start, separator := 0, -1
	for base := 0; base <= len(data)-blockSize; base += blockSize {
		mask := delimiterMask(data[base : base+blockSize])
		for mask != 0 {
			pos := base + bits.TrailingZeros64(mask)
			mask &= mask - 1
			if data[pos] == ';' {
				if separator < 0 {
					separator = pos
				}
				continue
			}
			if separator < 0 {
				return processScalar(data, start, table, final)
			}
			temp, valid := decodeField(data[separator:pos])
			if !valid {
				return processScalar(data, start, table, final)
			}
			table.Add(data[start:], separator-start, temp)
			start, separator = pos+1, -1
		}
	}
	// Resume at the last record boundary. This also handles an unterminated
	// final record and partial reads without padding or out-of-bounds loads.
	return processScalar(data, start, table, final)
}
