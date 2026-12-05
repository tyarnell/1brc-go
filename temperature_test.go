package brc

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"strings"
	"testing"
)

func TestPackedTemperatureDecoders(t *testing.T) {
	check := func(field string) {
		t.Helper()
		want, valid := referenceTemperature(field)
		got, ok := decodeField([]byte(";" + field))
		if ok != valid || (valid && got != want) {
			t.Fatalf("decodeField(%q) = (%d, %t), want (%d, %t)", field, got, ok, want, valid)
		}
		for _, suffix := range []string{"\nnext;", "next;"} {
			var buf [8]byte
			copy(buf[:], field+suffix)
			wantN := 0
			var wantTemp int32
			if nl := bytes.IndexByte(buf[:], '\n'); nl >= 0 {
				if value, valid := referenceTemperature(string(buf[:nl])); valid {
					wantTemp, wantN = value, nl+1
				}
			}
			temp, n := readTemperature(binary.LittleEndian.Uint64(buf[:]))
			if n != wantN || (n != 0 && temp != wantTemp) {
				t.Fatalf("readTemperature(%q) = (%d, %d), want (%d, %d)", buf, temp, n, wantTemp, wantN)
			}
		}
	}
	for tenths := -999; tenths <= 999; tenths++ {
		check(fmt.Sprintf("%.1f", float64(tenths)/10))
	}
	for _, value := range []string{"-0.0", "", "-", "1.", "123.4", "-123.4"} {
		check(value)
	}
	for _, layout := range []string{"7.3", "85.4", "-2.6", "-94.1"} {
		for i := range len(layout) {
			input := []byte(layout)
			for b := range 256 {
				input[i] = byte(b)
				check(string(input))
			}
		}
	}
}

func referenceTemperature(field string) (int32, bool) {
	digits, negative := strings.CutPrefix(field, "-")
	whole, fraction, ok := strings.Cut(digits, ".")
	if !ok || len(whole) < 1 || len(whole) > 2 || len(fraction) != 1 {
		return 0, false
	}
	var tenths int32
	for _, ch := range whole + fraction {
		if ch < '0' || ch > '9' {
			return 0, false
		}
		tenths = tenths*10 + ch - '0'
	}
	if negative {
		tenths = -tenths
	}
	return tenths, true
}
