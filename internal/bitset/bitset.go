// Package bitset implements a compact fixed-size bitmap using a slice of
// 64-bit words. It provides efficient O(1) bit operations and includes both
// single-threaded and concurrent-safe "test-and-set" primitives.
//
// This implementation is generic and does not assume any domain-specific
// meaning of bit positions. The caller supplies the maximum number of bits
// to allocate.
package bitset

import "sync/atomic"

const (
	WordSize        = uint64(64)
	IPv4Cardinality = uint64(1) << 32
)

// BitSet represents a fixed-size bitmap storing `length` bits.
// Bits are indexed in the range [0, length). The bitmap is backed by a
// slice of uint64 where each element stores 64 bits.
type BitSet struct {
	length uint64   // number of bits addressable by this BitSet
	set    []uint64 // underlying storage, 64 bits per element
}

// New allocates a BitSet capable of storing `length` bits. All bits are
// initially zero (unset). The BitSet is fixed in size; attempts to access
// indices >= length are silently ignored.
func New(length uint64) *BitSet {
	// Compute number of 64-bit words required, rounding up.
	words := int((length + WordSize - 1) / WordSize)

	return &BitSet{
		length: length,
		set:    make([]uint64, words),
	}
}

// TestAndSet sets bit i if it is currently unset and reports whether the bit
// transitioned from 0 to 1.
//
// This variant is optimized for single-threaded usage and performs no atomic
// operations. It MUST NOT be called concurrently from multiple goroutines.
//
//	Returns true  → bit was 0 and is now set.
//	Returns false → bit was already 1.
//
// If i >= length, the function returns false and performs no action.
func (b *BitSet) TestAndSet(i uint64) bool {
	if i >= b.length {
		return false
	}

	word := i / WordSize
	bit := i % WordSize
	mask := uint64(1) << bit

	w := &b.set[int(word)]
	if *w&mask != 0 {
		// Bit already set.
		return false
	}

	// Set bit from 0 → 1.
	*w |= mask
	return true
}

// TestAndSetAtomic is a concurrent-safe version of TestAndSet. It performs
// the same logical operation—set bit i if it was previously unset—but does so
// using atomic CAS loops to ensure correctness under concurrent updates.
//
// This version MAY be safely called by multiple goroutines in parallel.
//
//	Returns true  → bit was 0 and is now atomically set.
//	Returns false → bit was already 1.
//
// If i >= length, the function returns false and performs no action.
//
// The function uses a standard lock-free pattern:
//  1. Load old 64-bit word.
//  2. Check whether the target bit is already set.
//  3. Attempt CAS(old → old|mask).
//  4. Retry if another goroutine modified the word concurrently.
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

		// Already set: nothing to do.
		if old&mask != 0 {
			return false
		}

		// Attempt to set the bit. If CAS succeeds, we've set it exactly once.
		if atomic.CompareAndSwapUint64(ptr, old, old|mask) {
			return true
		}

		// CAS failed — another goroutine won the race. Retry with a fresh load.
	}
}
