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

// ParallelCounter implements a parallel algorithm for counting unique IPv4
// addresses in a file. The file is divided into byte ranges ("chunks"),
// and each worker processes one chunk independently. All workers update a
// single shared bitset using atomic operations.
type ParallelCounter struct {
	// NumWorkers specifies how many workers (goroutines) to spawn.
	// If <= 0, the constructor automatically falls back to GOMAXPROCS(0).
	NumWorkers int

	// BufferSize is the size of the buffered reader each worker uses.
	// If <= 0, the constructor assigns a default (64 KiB).
	BufferSize int
}

// fileChunk describes a byte range [start, end) assigned to a single worker.
// Chunks are guaranteed to start and end on line boundaries so that no line
// spans multiple chunks.
type fileChunk struct {
	i     int   // index of the worker responsible for this chunk (for error reporting)
	start int64 // inclusive starting byte offset
	end   int64 // exclusive ending byte offset
}

// processedFileChunk holds the result of processing one fileChunk:
// the count of new unique IPs seen in that chunk, and an error if one occurred.
type processedFileChunk struct {
	count uint64
	err   error
}

// NewParallelCounter constructs a ParallelCounter with validated worker count
// and buffer size. This ensures safe defaults even if callers pass invalid values.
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

// CountUniqueIPv4InFile is the main entry point. It computes file chunks
// (aligned to line boundaries) and processes them concurrently, returning
// the number of unique IPv4 addresses across the entire file.
func (c *ParallelCounter) CountUniqueIPv4InFile(f *os.File) (uint64, error) {
	fileChunks, err := c.computeFileChunks(f)
	if err != nil {
		return 0, err
	}

	count, err := c.processFileChunks(f, fileChunks)
	if err != nil {
		return 0, err
	}

	return count, nil
}

// computeFileChunks divides the file into NumWorkers contiguous byte ranges.
// To avoid splitting lines, each chunk boundary is adjusted to land exactly
// after the next newline ('\n') character. This ensures each worker always
// processes complete lines without overlap or gaps.
func (c *ParallelCounter) computeFileChunks(f *os.File) ([]fileChunk, error) {
	if c.NumWorkers < 1 {
		return nil, fmt.Errorf("numWorkers must be >= 1")
	}

	info, err := f.Stat()
	if err != nil {
		return []fileChunk{}, fmt.Errorf("stat file: %w", err)
	}

	size := info.Size()
	if size == 0 {
		// Empty file → no chunks, no work to do.
		return []fileChunk{}, nil
	}

	chunks := make([]fileChunk, c.NumWorkers)
	base := size / int64(c.NumWorkers)

	var offset int64

	for i := range c.NumWorkers {
		start := offset
		var end int64

		if i == c.NumWorkers-1 {
			// Last worker consumes everything remaining.
			end = size
		} else {
			// Calculate a tentative boundary based purely on byte size.
			tentativeEnd := min(start+base, size)

			// From the tentative boundary, scan forward until the end of the line
			// so chunk boundaries always fall at a newline.
			sr := io.NewSectionReader(f, tentativeEnd, size-tentativeEnd)
			br := bufio.NewReaderSize(sr, 64*1024)

			line, err := br.ReadBytes('\n')
			if err != nil && !errors.Is(err, io.EOF) {
				return nil, fmt.Errorf("computeChunks: %w", err)
			}

			// Extend end to include the remainder of the current line.
			end = min(tentativeEnd+int64(len(line)), size)
		}

		chunks[i] = fileChunk{
			i:     i,
			start: start,
			end:   end,
		}
		offset = end
	}

	return chunks, nil
}

// processFileChunks launches one goroutine per chunk to process its assigned
// section of the file. All workers share a single bitset, which must support
// atomic bit-setting. Once all workers complete, their individual results are
// aggregated into the final unique count.
func (c *ParallelCounter) processFileChunks(f *os.File, chunks []fileChunk) (uint64, error) {
	if len(chunks) == 0 {
		return 0, nil
	}

	processedChunks := make([]processedFileChunk, len(chunks))

	// Global bitset shared safely across all workers.
	set := bitset.New(bitset.IPv4Cardinality)

	var wg sync.WaitGroup
	wg.Add(len(chunks))

	for i, ch := range chunks {
		ch.i = i

		go func(i int, ch fileChunk) {
			defer wg.Done()

			count, err := c.processFileChunk(f, set, ch)
			processedChunks[i] = processedFileChunk{
				count: count,
				err:   err,
			}
		}(i, ch)
	}

	wg.Wait()

	// Aggregate counts unless a worker encountered an error.
	var uniqueCount uint64
	for _, res := range processedChunks {
		if res.err != nil {
			return 0, res.err
		}
		uniqueCount += res.count
	}

	return uniqueCount, nil
}

// processFileChunk reads and processes only the byte range assigned to this chunk.
// It uses an io.SectionReader to ensure the worker can neither read before 'start'
// nor beyond 'end'. Each line is parsed as an IPv4 address, and the address is
// added to the shared atomic bitset. The worker returns the count of *new* unique
// addresses discovered in its chunk.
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
			// Remove trailing newline and optional CR without extra allocation.
			n := len(line)
			if n > 0 && line[n-1] == '\n' {
				n--
			}
			if n > 0 && line[n-1] == '\r' {
				n--
			}

			if n > 0 {
				trimmedLine := line[:n]

				parsedIP, err := ParseIPv4Bytes(trimmedLine)
				if err != nil {
					continue
				}

				// Increment count only if this address has not been seen before.
				if set.TestAndSetAtomic(uint64(parsedIP)) {
					count++
				}
			}
		}

		if err != nil {
			if errors.Is(err, io.EOF) {
				break // normal completion for this chunk
			}
			return 0, fmt.Errorf("worker %d: read error: %w", ch.i, err)
		}
	}

	return count, nil
}
