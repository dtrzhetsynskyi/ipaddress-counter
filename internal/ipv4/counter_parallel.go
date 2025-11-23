package ipv4

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"sync"

	"github.com/dtrzhetsynskyi/ipcounter/internal/bitset"
)

// CountUniqueIPv4Parallel counts unique IPv4 addresses in the file referenced
// by f using multiple workers. The file is split into byte ranges (chunks),
// and each worker parses its own chunk in parallel.
//
// Each worker:
//   - reads from its own section of the file (using SectionReader),
//   - discards any partial line at the start (except worker 0),
//   - parses complete lines as IPv4 addresses,
//   - updates a shared bitset using atomic TestAndSet.
//
// The function assumes one IPv4 address per line in dotted-decimal notation.
// The file must be seekable (i.e. *os.File). The caller is responsible for
// opening and closing the file.
func CountUniqueIPv4Parallel(f *os.File, numWorkers int, bufferSize int) (uint64, error) {
	if numWorkers <= 0 {
		numWorkers = runtime.GOMAXPROCS(0)
		if numWorkers < 1 {
			numWorkers = 1
		}
	}

	info, err := f.Stat()
	if err != nil {
		return 0, fmt.Errorf("stat file: %w", err)
	}
	size := info.Size()
	if size == 0 {
		return 0, nil
	}

	// Global bitset shared by all workers. Each worker uses atomic updates,
	// so no additional synchronization is required around the bitset.
	set := bitset.New(uint64(1) << 32)

	type workerResult struct {
		count uint64
		err   error
	}

	results := make([]workerResult, numWorkers)

	var wg sync.WaitGroup
	wg.Add(numWorkers)

	chunkSize := size / int64(numWorkers)

	for i := 0; i < numWorkers; i++ {
		i := i // capture loop variable

		start := int64(i) * chunkSize
		end := start + chunkSize
		if i == numWorkers-1 {
			// Last worker takes any remainder.
			end = size
		}

		go func(idx int, start, end int64) {
			defer wg.Done()

			count, err := processChunk(f, set, idx, start, end, bufferSize)
			results[idx] = workerResult{
				count: count,
				err:   err,
			}
		}(i, start, end)
	}

	wg.Wait()

	var total uint64
	for _, res := range results {
		if res.err != nil {
			return 0, res.err
		}
		total += res.count
	}

	return total, nil
}

// processChunk processes a byte range [start, end) of the file.
//
// It uses a SectionReader to confine reads to that range. For workers
// with idx > 0, the first line in the chunk may start in the middle of
// a line from the previous chunk; in that case we read and discard up to
// the next newline so that only one worker processes each full line.
//
// The last partial line in a chunk (one that reaches EOF of the section
// without a newline) is also discarded; it will be completed and fully
// handled by the next worker.
func processChunk(r io.ReaderAt, set *bitset.BitSet, idx int, start, end int64, bufferSize int) (uint64, error) {
	length := end - start
	if length <= 0 {
		return 0, nil
	}

	section := io.NewSectionReader(r, start, length)
	br := bufio.NewReaderSize(section, bufferSize)

	var count uint64

	// If this is not the first chunk, discard the first (possibly partial) line
	// so that only the preceding chunk's worker processes it fully.
	if idx > 0 {
		_, err := br.ReadBytes('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return 0, fmt.Errorf("worker %d: discard first line: %w", idx, err)
		}
		// If EOF here, this chunk has no complete lines.
		if errors.Is(err, io.EOF) {
			return 0, nil
		}
	}

	for {
		line, err := br.ReadBytes('\n')

		if len(line) > 0 {
			// Trim trailing newline characters without allocation.
			n := len(line)
			if n > 0 && line[n-1] == '\n' {
				n--
			}
			if n > 0 && line[n-1] == '\r' {
				n--
			}

			if n > 0 {
				trimmed := line[:n]

				// If we hit EOF on the section and there was no newline,
				// this is a partial line that belongs to the next chunk.
				if errors.Is(err, io.EOF) && line[len(line)-1] != '\n' {
					// Discard partial line.
				} else {
					ip, perr := ParseIPv4Bytes(trimmed)
					if perr != nil {
						return 0, fmt.Errorf("worker %d: invalid IP %q: %w", idx, string(trimmed), perr)
					}

					if set.TestAndSetAtomic(uint64(ip)) {
						count++
					}
				}
			}
		}

		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return 0, fmt.Errorf("worker %d: read error: %w", idx, err)
		}
	}

	return count, nil
}
