package generator

import "fmt"

func convertBytes(num float64) string {
	units := []string{"bytes", "KiB", "MiB", "GiB"}
	for _, unit := range units {
		if num < 1024.0 {
			return fmt.Sprintf("%3.1f %s", num, unit)
		}
		num /= 1024.0
	}
	return fmt.Sprintf("%3.1f GiB", num)
}

func formatElapsedTime(seconds float64) string {
	if seconds < 60 {
		return fmt.Sprintf("%.3f seconds", seconds)
	} else if seconds < 3600 {
		m := int(seconds) / 60
		s := int(seconds) % 60
		return fmt.Sprintf("%d minutes %d seconds", m, s)
	} else {
		h := int(seconds) / 3600
		rem := int(seconds) % 3600
		m := rem / 60
		s := rem % 60
		if m == 0 {
			return fmt.Sprintf("%d hours %d seconds", h, s)
		}
		return fmt.Sprintf("%d hours %d minutes %d seconds", h, m, s)
	}
}

func estimateFileSize(stationNames []string, numRows int) string {
	totalNameBytes := 0
	for _, s := range stationNames {
		totalNameBytes += len([]byte(s))
	}
	avgNameBytes := float64(totalNameBytes) / float64(len(stationNames))
	avgTempBytes := 4.400200100050025
	avgLineLength := avgNameBytes + avgTempBytes + 2
	humanFileSize := convertBytes(float64(numRows) * avgLineLength)
	return fmt.Sprintf("Estimated max file size is:  %s.", humanFileSize)
}
