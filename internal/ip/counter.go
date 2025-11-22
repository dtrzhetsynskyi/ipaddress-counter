package ip

import (
	"bufio"
	"fmt"
	"io"

	"github.com/dtrzhetsynskyi/ipcounter/internal/bitset"
)

const ipv4Space = uint64(1) << 32

func CountUniqueIPv4(r io.Reader) (uint64, error) {
	var count uint64

	set := bitset.New(ipv4Space)
	scanner := bufio.NewScanner(r)

	for scanner.Scan() {
		line := scanner.Text()
		parsedIP, err := ParseIPv4(line)
		if err != nil {
			return 0, fmt.Errorf("CountUnique: invalid IP %q: %w", line, err)
		}

		bit := uint64(parsedIP)
		if !set.Test(uint64(bit)) {
			count += 1
			set.Set(uint64(bit))
		}
	}
	if err := scanner.Err(); err != nil {
		return 0, err
	}

	return count, nil
}
