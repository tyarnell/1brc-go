//go:build goexperiment.simd

package generator

import "simd"

func generateBatches(stations *[stationChoices]string, temperatures *[temperatureBins]string, jobs <-chan batch, ready chan<- batch) {
	lowHalf := simd.BroadcastUint32s(0xffff)
	lanes := lowHalf.Len()
	random := make([]uint32, lanes)
	stationIndices := make([]uint32, lanes)
	tempIndices := make([]uint32, lanes)
	for chunk := range jobs {
		for remaining := chunk.rows; remaining > 0; {
			count := min(lanes, remaining)
			for i := range random[:count] {
				random[i] = randomMeasurement()
			}
			values := simd.LoadUint32s(random)
			values.ShiftAllRight(16).Store(stationIndices)
			values.And(lowHalf).ShiftAllRight(4).Store(tempIndices)
			for i := range count {
				chunk.data = append(chunk.data, stations[stationIndices[i]]...)
				chunk.data = append(chunk.data, temperatures[tempIndices[i]]...)
			}
			remaining -= count
		}
		ready <- chunk
	}
}
