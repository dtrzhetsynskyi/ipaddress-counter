package ipv4

import "testing"

func TestParseIPv4Valid(t *testing.T) {
	tests := map[string]uint32{
		"0.0.0.0":         0,
		"1.2.3.4":         0x01020304,
		"255.255.255.255": 0xFFFFFFFF,
		"10.0.1.255":      (10<<24 | 1<<8 | 255),
	}

	for input, want := range tests {
		got, err := ParseIPv4([]byte(input))
		if err != nil {
			t.Fatalf("unexpected error for %s: %v", input, err)
		}
		if got != want {
			t.Fatalf("ParseIPv4(%s) = %08x, want %08x", input, got, want)
		}
	}
}

func TestParseIPv4Invalid(t *testing.T) {
	invalid := []string{
		"",
		"1",
		"999.1.1.1",
		"1.1.1",
		"1.1.1.1.1",
		"abc.def.ghi.jkl",
		"300.2.3.4",
		"1.2.3.-5",
	}

	for _, s := range invalid {
		if _, err := ParseIPv4([]byte(s)); err == nil {
			t.Fatalf("expected error for input %s", s)
		}
	}
}

func BenchmarkParseIPv4(b *testing.B) {
	b.ReportAllocs()

	inputs := [][]byte{
		[]byte("192.168.1.1"),
		[]byte("10.0.0.1"),
		[]byte("172.16.0.1"),
		[]byte("255.255.255.255"),
		[]byte("0.0.0.0"),
		[]byte("127.0.0.1"),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ip := inputs[i%len(inputs)]
		if _, err := ParseIPv4(ip); err != nil {
			b.Fatalf("unexpected error: %v", err)
		}
	}
}
