package ipv4

import "errors"

// ErrorInvalidIPv4 is returned when the input is not a valid IPv4 address.
var ErrorInvalidIPv4 = errors.New("invalid IPv4 address")

// ParseIPv4 parses a dotted-decimal IPv4 address from a byte slice.
// It performs strict validation and returns the packed 32-bit representation.
func ParseIPv4(b []byte) (uint32, error) {
	var octets [4]uint32
	var octetIdx int
	var value uint32
	hasDigit := false

	if len(b) == 0 {
		return 0, ErrorInvalidIPv4
	}

	for i := 0; i < len(b); i++ {
		c := b[i]

		switch {
		case c >= '0' && c <= '9':
			// Accumulate digit into current octet.
			hasDigit = true
			value = value*10 + uint32(c-'0')
			if value > 255 {
				return 0, ErrorInvalidIPv4
			}

		case c == '.':
			// A dot must follow digits and may appear only three times.
			if !hasDigit || octetIdx >= 3 {
				return 0, ErrorInvalidIPv4
			}
			octets[octetIdx] = value
			octetIdx++
			value = 0
			hasDigit = false

		default:
			// Invalid character.
			return 0, ErrorInvalidIPv4
		}
	}

	// Final octet must contain digits; must have exactly four octets.
	if !hasDigit || octetIdx != 3 {
		return 0, ErrorInvalidIPv4
	}
	octets[3] = value

	// Pack into a 32-bit integer.
	ip := (octets[0] << 24) |
		(octets[1] << 16) |
		(octets[2] << 8) |
		octets[3]

	return ip, nil
}
