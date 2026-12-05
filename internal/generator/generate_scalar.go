//go:build !goexperiment.simd

package generator

func generateBatches(stations *[stationChoices]string, temperatures *[temperatureBins]string, jobs <-chan batch, ready chan<- batch) {
	for chunk := range jobs {
		for range chunk.rows {
			value := randomMeasurement()
			station := value >> 16
			temperature := uint16(value) >> 4
			chunk.data = append(chunk.data, stations[station]...)
			chunk.data = append(chunk.data, temperatures[temperature]...)
		}
		ready <- chunk
	}
}
