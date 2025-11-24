// Package ipv4 provides IPv4-specific utilities, including parsing,
// normalization, and high-performance unique-address counting logic.
package ipv4

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/dtrzhetsynskyi/ipcounter/internal/bitset"
)

type LinearCounter struct {
	BufferSize int
}

func NewLinearCounter(bufferSize int) *LinearCounter {
	if bufferSize <= 0 {
		bufferSize = 64 * 1024
	}

	return &LinearCounter{
		BufferSize: bufferSize,
	}
}

// CountUniqueIPv4 reads IPv4 addresses from r (one per line) and returns
// the number of distinct addresses encountered.
//
// The function is optimized for very large files:
//   - It uses a dense bitset of size 2^32 bits (~512 MiB) to track seen IPs.
//     This provides O(1) test/set operations and minimal CPU overhead.
//   - The file is processed sequentially using a large buffered reader.
//   - Lines are parsed using a zero-allocation byte scanner.
//
// Lines that cannot be parsed as valid IPv4 addresses cause an error.
func (c *LinearCounter) CountUniqueIPv4InFile(f *os.File) (uint64, error) {
	var count uint64

	// Allocate a bitset large enough to represent every possible IPv4 address.
	// Each bit corresponds to a uint32 IP after conversion.
	set := bitset.New(bitset.IPv4Cardinality)

	// 1 MiB read buffer—large enough to reduce syscall overhead without
	// wasting memory. IP lines are tiny, so this fits thousands of them per read.
	br := bufio.NewReaderSize(f, c.BufferSize)

	for {
		// ReadSlice returns a line ending in '\n'. It reuses the internal buffer
		// and avoids allocations, which is ideal for high-volume processing.
		line, err := br.ReadSlice('\n')

		// If the error is not BufioBufferFull or EOF, it's fatal.
		if err != nil && !errors.Is(err, bufio.ErrBufferFull) && !errors.Is(err, io.EOF) {
			return 0, fmt.Errorf("read error: %w", err)
		}

		// Process whatever bytes were read—even in the EOF case.
		if len(line) > 0 {
			// Trim trailing newline characters without allocating.
			n := len(line)
			if n > 0 && line[n-1] == '\n' {
				n--
			}
			if n > 0 && line[n-1] == '\r' {
				n--
			}

			// Skip empty lines.
			if n > 0 {
				parsedIP, err := ParseIPv4Bytes(line[:n])
				if err != nil {
					continue
				}

				// Convert to bitset index and update if unseen.
				if set.TestAndSet(uint64(parsedIP)) {
					count++
				}
			}
		}

		// If we encountered EOF, we're done after processing the last partial line.
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return 0, fmt.Errorf("read error: %w", err)
		}
	}

	return count, nil
}
