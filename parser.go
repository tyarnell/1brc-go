package brc

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math/bits"

	"brc-go/internal/station"
)

// processScalar resumes at a record boundary and returns the start of the
// unfinished record, or len(data) if it consumed the whole buffer.
func processScalar(data []byte, start int, table *station.Table, final bool) (int, error) {
	for start < len(data) {
		separator, complete, err := scanStation(data, start)
		if err != nil {
			return 0, err
		}
		if !complete {
			if final {
				return 0, fmt.Errorf("incomplete measurement %q", data[start:])
			}
			return start, nil
		}
		value := data[separator+1:]
		if len(value) >= 8 {
			temp, n := readTemperature(binary.LittleEndian.Uint64(value))
			if n > 0 {
				table.Add(data[start:], separator-start, temp)
				start = separator + 1 + n
				continue
			}
		}
		n := bytes.IndexByte(value, '\n')
		if n < 0 {
			if !final {
				return start, nil
			}
			n = len(value)
		}
		station := data[start:separator]
		temp, valid := decodeField(data[separator : separator+1+n])
		if !valid {
			return 0, fmt.Errorf("station %q: invalid temperature %q", station, value[:n])
		}
		table.Add(data[start:], len(station), temp)
		start = min(separator+1+n+1, len(data))
	}
	return start, nil
}

// scanStation returns the first semicolon and rejects a newline before it.
func scanStation(data []byte, start int) (int, bool, error) {
	const (
		semicolon = 0x3b3b3b3b3b3b3b3b
		newline   = 0x0a0a0a0a0a0a0a0a
		ones      = 0x0101010101010101
		highBits  = 0x8080808080808080
	)

	position := start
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
				return 0, false, fmt.Errorf("missing temperature for station %q", data[start:end])
			}
			return end, true, nil
		}
		position += 8
	}

	for position < len(data) {
		switch data[position] {
		case ';':
			return position, true, nil
		case '\n':
			return 0, false, fmt.Errorf("missing temperature for station %q", data[start:position])
		default:
			position++
		}
	}
	return position, false, nil
}
