package brc

import "encoding/binary"

// decodeTemperatureWord expects two whole digits, a decimal point, and one
// fractional digit in the low four bytes (for example "07.3").
func decodeTemperatureWord(raw uint32) (int32, bool) {
	digits := raw ^ 0x302e3030
	// Valid digits become 0..9 and the decimal point becomes zero.
	// Adding six makes 10..15 spill into their high nibble.
	if (digits|(digits+0x06000606))&0xf0fff0f0 != 0 {
		return 0, false
	}
	// Align 100*tens, 10*ones and fraction at bit 24 of the product.
	tenths := (uint64(digits) * (100<<24 | 10<<16 | 1) >> 24) & 1023
	return int32(tenths), true
}

// readTemperature also consumes the newline. A zero length selects the
// general path for partial or malformed records.
func readTemperature(raw uint64) (int32, int) {
	negative := byte(raw) == '-'
	consumed := 5
	if negative {
		raw >>= 8
		consumed++
	}
	if byte(raw>>8) == '.' {
		raw = raw<<8 | '0'
		consumed--
	}
	temp, valid := decodeTemperatureWord(uint32(raw))
	if !valid || byte(raw>>32) != '\n' {
		return 0, 0
	}
	if negative {
		temp = -temp
	}
	return temp, consumed
}

// decodeField includes the preceding semicolon so a four-byte load ending at
// the fraction is also in bounds for a one-digit temperature such as "9.9".
func decodeField(field []byte) (int32, bool) {
	length := len(field) - 1
	if uint(length-3) > 2 {
		return 0, false
	}
	negative := field[1] == '-'
	if negative {
		length--
	}
	word := binary.LittleEndian.Uint32(field[len(field)-4:])
	if length == 3 {
		word = (word &^ 0xff) | '0'
	} else if length != 4 {
		return 0, false
	}
	temp, valid := decodeTemperatureWord(word)
	if negative {
		temp = -temp
	}
	return temp, valid
}
