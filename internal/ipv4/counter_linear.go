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

// LinearCounter scans a file sequentially and counts unique IPv4 addresses.
type LinearCounter struct {
	// BufferSize is the size of the bufio.Reader buffer used when reading.
	BufferSize int
}

// NewLinearCounter constructs a LinearCounter with a sane default buffer size.
func NewLinearCounter(bufferSize int) *LinearCounter {
	if bufferSize <= 0 {
		bufferSize = 64 * 1024
	}
	return &LinearCounter{BufferSize: bufferSize}
}

// CountUniqueIPv4InFile counts unique IPv4 addresses in a file using a single thread.
// The file is expected to contain one IPv4 address per line in dotted-decimal form.
func (c *LinearCounter) CountUniqueIPv4InFile(f *os.File) (uint64, error) {
	var count uint64

	set := bitset.NewBitset(bitset.IPv4Cardinality)
	br := bufio.NewReaderSize(f, c.BufferSize)

	for {
		// Read until '\n', but allow partial lines when the buffer is too small.
		line, err := br.ReadSlice('\n')
		if err != nil && !errors.Is(err, bufio.ErrBufferFull) && !errors.Is(err, io.EOF) {
			return 0, fmt.Errorf("read error: %w", err)
		}

		if len(line) > 0 {
			// Trim trailing newline/CR without allocation.
			n := len(line)
			if n > 0 && line[n-1] == '\n' {
				n--
			}
			if n > 0 && line[n-1] == '\r' {
				n--
			}

			// Skip empty lines.
			if n > 0 {
				parsedIP, perr := ParseIPv4(line[:n])
				if perr == nil && set.TestAndSet(uint64(parsedIP)) {
					count++
				}
			}
		}

		if err != nil {
			// EOF: all data consumed.
			if errors.Is(err, io.EOF) {
				break
			}
			// ErrBufferFull: line longer than buffer; continue reading the rest.
			if errors.Is(err, bufio.ErrBufferFull) {
				continue
			}
			return 0, fmt.Errorf("read error: %w", err)
		}
	}

	return count, nil
}
