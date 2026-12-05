//go:build !goexperiment.simd || (!arm64 && !amd64)

package brc

import "brc-go/internal/station"

func processMeasurements(data []byte, table *station.Table, final bool) (int, error) {
	return processScalar(data, 0, table, final)
}
