package ip

import (
	"fmt"
	"strings"
)

func ParseIPv4(s string) (uint32, error) {
	s = strings.TrimSpace(s)
	if len(s) == 0 {
		return 0, fmt.Errorf("empty IPv4 string")
	}

	var octets [4]uint32
	var octetIdx int
	var value uint32
	hasDigit := false

	for i := 0; i < len(s); i++ {
		c := s[i]

		switch {
		case c >= '0' && c <= '9':
			hasDigit = true
			value = value*10 + uint32(c-'0')
			if value > 255 {
				return 0, fmt.Errorf("ParseIPv4: invalid IPv4 %q, octet out of range", s)
			}

		case c == '.':
			if !hasDigit || octetIdx >= 3 {
				return 0, fmt.Errorf("ParseIPv4: invalid IPv4 %q, bad dot placement", s)
			}
			octets[octetIdx] = value
			octetIdx++
			value = 0
			hasDigit = false

		default:
			return 0, fmt.Errorf("ParseIPv4: invalid IPv4 %q, invalid character %q", s, c)
		}
	}

	if !hasDigit || octetIdx != 3 {
		return 0, fmt.Errorf("ParseIPv4: invalid IPv4 %q, wrong number of octets", s)
	}
	octets[3] = value

	ip := (octets[0] << 24) |
		(octets[1] << 16) |
		(octets[2] << 8) |
		octets[3]

	return ip, nil
}
