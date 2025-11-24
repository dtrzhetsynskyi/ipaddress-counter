package ipv4

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
)

// fileChunk describes a byte range [start, end) assigned to a worker.
// Chunk boundaries are adjusted to line endings so no line is split.
type fileChunk struct {
	i     int   // worker index (for error reporting)
	start int64 // inclusive starting byte offset
	end   int64 // exclusive ending byte offset
}

// chunkFile splits the file into numChunks contiguous byte ranges.
// Each chunk boundary is moved forward to the next newline so that
// every line is fully contained in exactly one chunk.
func chunkFile(f *os.File, numChunks int) ([]fileChunk, error) {
	if numChunks < 1 {
		return nil, fmt.Errorf("numWorkers must be >= 1")
	}

	info, err := f.Stat()
	if err != nil {
		return nil, fmt.Errorf("stat file: %w", err)
	}

	size := info.Size()
	if size == 0 {
		return nil, nil
	}

	chunks := make([]fileChunk, numChunks)
	base := size / int64(numChunks)

	var offset int64

	for i := range numChunks {
		start := offset
		var end int64

		if i == numChunks-1 {
			// Last chunk takes the remainder.
			end = size
		} else {
			// Tentative boundary based on equal byte splits.
			tentativeEnd := min(start+base, size)

			// Move boundary forward to the end of the current line.
			sr := io.NewSectionReader(f, tentativeEnd, size-tentativeEnd)
			br := bufio.NewReaderSize(sr, 64*1024)

			line, err := br.ReadBytes('\n')
			if err != nil && !errors.Is(err, io.EOF) {
				return nil, fmt.Errorf("chunkFile: %w", err)
			}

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
