package ipv4

import (
	"os"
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
