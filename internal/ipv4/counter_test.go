package ipv4

import (
	"os"
	"strings"
	"testing"
)

func TestCountersMatch(t *testing.T) {
	f, err := os.CreateTemp("", "ips")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(f.Name())

	ips := "1.1.1.1\n2.2.2.2\n1.1.1.1\n3.3.3.3\n"
	if _, err := f.WriteString(ips); err != nil {
		t.Fatalf("write temp file: %v", err)
	}
	if _, err := f.Seek(0, 0); err != nil {
		t.Fatalf("seek: %v", err)
	}

	lin := NewLinearCounter(64 * 1024)
	par := NewParallelCounter(4, 64*1024)

	got1, err := lin.CountUniqueIPv4InFile(f)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := f.Seek(0, 0); err != nil {
		t.Fatalf("seek: %v", err)
	}

	got2, err := par.CountUniqueIPv4InFile(f)
	if err != nil {
		t.Fatal(err)
	}

	if got1 != got2 {
		t.Fatalf("linear=%d parallel=%d", got1, got2)
	}
}

func newTestFile(b *testing.B, numLines int) *os.File {
	b.Helper()

	f, err := os.CreateTemp("", "ipcounter-bench-*.txt")
	if err != nil {
		b.Fatalf("CreateTemp: %v", err)
	}

	var sb strings.Builder
	for i := 0; i < numLines; i++ {
		// Some repetition, some variation
		switch i % 4 {
		case 0:
			sb.WriteString("1.1.1.1\n")
		case 1:
			sb.WriteString("2.2.2.2\n")
		case 2:
			sb.WriteString("3.3.3.3\n")
		default:
			sb.WriteString("4.4.4.4\n")
		}
	}

	if _, err := f.WriteString(sb.String()); err != nil {
		b.Fatalf("write temp file: %v", err)
	}
	if _, err := f.Seek(0, 0); err != nil {
		b.Fatalf("seek: %v", err)
	}

	b.Cleanup(func() {
		f.Close()
		os.Remove(f.Name())
	})

	return f
}

func BenchmarkLinearCounter(b *testing.B) {
	b.ReportAllocs()

	f := newTestFile(b, 100000) // 100k lines
	counter := NewLinearCounter(64 * 1024)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := f.Seek(0, 0); err != nil {
			b.Fatalf("seek: %v", err)
		}
		if _, err := counter.CountUniqueIPv4InFile(f); err != nil {
			b.Fatalf("CountUniqueIPv4InFile: %v", err)
		}
	}
}

func BenchmarkParallelCounter(b *testing.B) {
	b.ReportAllocs()

	f := newTestFile(b, 100000)
	counter := NewParallelCounter(4, 64*1024)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := f.Seek(0, 0); err != nil {
			b.Fatalf("seek: %v", err)
		}
		if _, err := counter.CountUniqueIPv4InFile(f); err != nil {
			b.Fatalf("CountUniqueIPv4InFile: %v", err)
		}
	}
}
