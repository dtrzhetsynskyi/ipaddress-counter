// Package bitset provides a compact fixed-size bitmap backed by 64-bit words.
// It supports O(1) bit operations, including a lock-free atomic test-and-set.
package bitset

import "sync/atomic"

const (
	WordSize        = uint64(64)
	IPv4Cardinality = uint64(1) << 32
)

// BitSet stores `length` bits indexed in [0, length).
type BitSet struct {
	length uint64
	set    []uint64
}

// NewBitset allocates a BitSet with the given number of bits.
func NewBitset(length uint64) *BitSet {
	words := int((length + WordSize - 1) / WordSize)
	return &BitSet{
		length: length,
		set:    make([]uint64, words),
	}
}

// TestAndSet sets bit i if it was previously unset.
// Single-threaded only; not safe for concurrent use.
func (b *BitSet) TestAndSet(i uint64) bool {
	if i >= b.length {
		return false
	}

	word := i / WordSize
	bit := i % WordSize
	mask := uint64(1) << bit
	w := &b.set[int(word)]

	if *w&mask != 0 {
		return false
	}

	*w |= mask
	return true
}

// TestAndSetAtomic is the concurrent-safe version of TestAndSet.
// It uses CAS to set the bit exactly once.
func (b *BitSet) TestAndSetAtomic(i uint64) bool {
	if i >= b.length {
		return false
	}

	word := i / WordSize
	bit := i % WordSize
	mask := uint64(1) << bit

	ptr := &b.set[int(word)]

	for {
		old := atomic.LoadUint64(ptr)

		if old&mask != 0 {
			return false
		}
		if atomic.CompareAndSwapUint64(ptr, old, old|mask) {
			return true
		}
	}
}
