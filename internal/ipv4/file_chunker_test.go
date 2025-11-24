package ipv4

import (
	"os"
	"testing"
)

func TestChunkFile_NoSplitLines(t *testing.T) {
	f, err := os.CreateTemp("", "chunktest")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(f.Name())

	// 5 lines, irregular sizes
	data := "aaa\nbbbb\ncc\n1234567890\nx\n"
	f.WriteString(data)
	f.Seek(0, 0)

	chunks, err := chunkFile(f, 3)
	if err != nil {
		t.Fatalf("chunkFile error: %v", err)
	}

	// Each chunk must end at a '\n'
	for _, ch := range chunks {
		buf := make([]byte, 1)
		f.ReadAt(buf, ch.end-1)
		if buf[0] != '\n' {
			t.Fatalf("chunk %d ends at %q, not newline", ch.i, buf[0])
		}
	}
}
