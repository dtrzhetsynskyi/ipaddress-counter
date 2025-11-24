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

// ParallelCounter counts unique IPv4 addresses using multiple worker goroutines.
type ParallelCounter struct {
	// NumWorkers is the number of worker goroutines to spawn.
	// If <= 0, the constructor falls back to GOMAXPROCS(0).
	NumWorkers int

	// BufferSize is the size of the buffered reader each worker uses.
	// If <= 0, the constructor assigns a default (64 KiB).
	BufferSize int
}

type workerResult struct {
	count uint64
	err   error
}

// NewParallelCounter constructs a ParallelCounter with validated worker count
// and buffer size.
func NewParallelCounter(numWorkers, bufferSize int) *ParallelCounter {
	if numWorkers <= 0 {
		numWorkers = runtime.GOMAXPROCS(0)
	}

	if bufferSize <= 0 {
		bufferSize = 64 * 1024
	}

	return &ParallelCounter{
		NumWorkers: numWorkers,
		BufferSize: bufferSize,
	}
}

// CountUniqueIPv4InFile splits the file into chunks, processes them in parallel,
// and returns the total number of unique IPv4 addresses found.
func (c *ParallelCounter) CountUniqueIPv4InFile(f *os.File) (uint64, error) {
	fileChunks, err := chunkFile(f, c.NumWorkers)
	if err != nil {
		return 0, err
	}

	workerResults, err := c.processFileChunksWithWorkers(f, fileChunks)
	if err != nil {
		return 0, err
	}

	count, err := c.processWorkerResults(workerResults)
	if err != nil {
		return 0, err
	}

	return count, nil
}

// processFileChunksWithWorkers starts one worker per chunk and waits for all
// of them to finish, returning their individual results.
func (c *ParallelCounter) processFileChunksWithWorkers(f *os.File, chunks []fileChunk) ([]workerResult, error) {
	if len(chunks) == 0 {
		return nil, nil
	}

	results := make([]workerResult, len(chunks))

	// Global bitset shared safely across all workers.
	set := bitset.NewBitset(bitset.IPv4Cardinality)

	var wg sync.WaitGroup
	wg.Add(len(chunks))

	for i, ch := range chunks {
		ch.i = i

		go func(i int, ch fileChunk) {
			defer wg.Done()

			count, err := c.processFileChunk(f, set, ch)
			results[i] = workerResult{
				count: count,
				err:   err,
			}
		}(i, ch)
	}

	wg.Wait()

	return results, nil
}

// processFileChunk reads and processes only the byte range assigned to this chunk,
// updating the shared bitset and returning the number of new unique IPs seen.
func (c *ParallelCounter) processFileChunk(r io.ReaderAt, set *bitset.BitSet, ch fileChunk) (uint64, error) {
	var count uint64

	length := ch.end - ch.start
	if length <= 0 {
		return 0, nil
	}

	// Limit reads strictly to [start, end).
	section := io.NewSectionReader(r, ch.start, length)
	br := bufio.NewReaderSize(section, c.BufferSize)

	for {
		line, err := br.ReadBytes('\n')

		if len(line) > 0 {
			// Trim trailing newline and optional CR without allocation.
			n := len(line)
			if n > 0 && line[n-1] == '\n' {
				n--
			}
			if n > 0 && line[n-1] == '\r' {
				n--
			}

			if n > 0 {
				parsedIP, perr := ParseIPv4(line[:n])
				if perr == nil {
					if set.TestAndSetAtomic(uint64(parsedIP)) {
						count++
					}
				}
			}
		}

		if err != nil {
			// EOF: all data consumed.
			if errors.Is(err, io.EOF) {
				break
			}
			return 0, fmt.Errorf("worker %d: read error: %w", ch.i, err)
		}
	}

	return count, nil
}

// processWorkerResults aggregates counts from all workers and fails fast
// if any worker returned an error.
func (c *ParallelCounter) processWorkerResults(results []workerResult) (uint64, error) {
	var count uint64
	for _, res := range results {
		if res.err != nil {
			return 0, res.err
		}
		count += res.count
	}
	return count, nil
}
