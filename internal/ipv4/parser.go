package ipv4

import "errors"

// ErrInvalidIPv4 is returned when an input byte slice cannot be parsed
// as a valid dotted-decimal IPv4 address.
var ErrInvalidIPv4 = errors.New("invalid IPv4 address")

// ParseIPv4Bytes parses a dotted-decimal IPv4 address from b and returns
// its 32-bit numeric representation.
//
// This parser is optimized for high-volume log processing:
//   - It performs no allocations.
//   - It does not accept surrounding whitespace.
//   - It validates octet boundaries and numeric ranges precisely.
//   - It rejects malformed input early.
//
// Example accepted input: "192.168.0.1"
func ParseIPv4Bytes(b []byte) (uint32, error) {
	var octets [4]uint32
	var octetIdx int
	var value uint32
	hasDigit := false

	if len(b) == 0 {
		return 0, ErrInvalidIPv4
	}

	for i := 0; i < len(b); i++ {
		c := b[i]

		switch {
		case c >= '0' && c <= '9':
			// Accumulate digit into current octet.
			hasDigit = true
			value = value*10 + uint32(c-'0')
			if value > 255 {
				return 0, ErrInvalidIPv4
			}

		case c == '.':
			// A dot must follow at least one digit and can appear only three times.
			if !hasDigit || octetIdx >= 3 {
				return 0, ErrInvalidIPv4
			}
			octets[octetIdx] = value
			octetIdx++
			value = 0
			hasDigit = false

		default:
			// Any other character disqualifies the input.
			return 0, ErrInvalidIPv4
		}
	}

	// The final octet must contain digits, and exactly four octets must be present.
	if !hasDigit || octetIdx != 3 {
		return 0, ErrInvalidIPv4
	}
	octets[3] = value

	// Pack the 4 octets into a single uint32.
	ip := (octets[0] << 24) |
		(octets[1] << 16) |
		(octets[2] << 8) |
		octets[3]

	return ip, nil
}
