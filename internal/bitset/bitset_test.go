package bitset

import "testing"

func TestBitSetSingleThreaded(t *testing.T) {
	b := NewBitset(128)

	if b.TestAndSet(5) != true {
		t.Fatal("expected bit 5 to be set first time")
	}
	if b.TestAndSet(5) != false {
		t.Fatal("expected bit 5 to be already set")
	}
}

func TestBitSetAtomic(t *testing.T) {
	b := NewBitset(128)

	done := make(chan bool)
	go func() {
		for i := 0; i < 1000; i++ {
			b.TestAndSetAtomic(7)
		}
		done <- true
	}()
	go func() {
		for i := 0; i < 1000; i++ {
			b.TestAndSetAtomic(7)
		}
		done <- true
	}()
	<-done
	<-done

	// Bit must be set exactly once.
	if b.TestAndSetAtomic(7) != false {
		t.Fatal("bit should remain set")
	}
}

func BenchmarkBitSetTestAndSetAtomic(b *testing.B) {
	b.ReportAllocs()

	const size = 1 << 20 // 1M bits
	bs := NewBitset(size)
	index := uint64(123456)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = bs.TestAndSetAtomic(index)
	}
}

func BenchmarkBitSetTestAndSetAtomicParallel(b *testing.B) {
	b.ReportAllocs()

	const size = 1 << 20
	bs := NewBitset(size)
	index := uint64(123456)

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_ = bs.TestAndSetAtomic(index)
		}
	})
}
