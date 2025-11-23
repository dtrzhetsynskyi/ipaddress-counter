// Package bitset implements a compact fixed-size bitmap using a slice of
// 64-bit words. It provides efficient O(1) Test and Set operations.
//
// This implementation is generic and does not assume any domain-specific
// interpretation of the bit indices.
package bitset

const wordSize = uint64(64)

// BitSet represents a bitmap of a fixed number of bits.
// Bits are indexed in the range [0, length).
type BitSet struct {
	length uint64   // number of available bits
	set    []uint64 // backing storage, 64 bits per element
}

// New creates a new BitSet capable of storing `length` bits.
// All bits are initially unset.
//
// The size is fixed: attempts to access indices >= length are ignored.
func New(length uint64) *BitSet {
	// Round up to the nearest whole word.
	words := int((length + wordSize - 1) / wordSize)

	return &BitSet{
		length: length,
		set:    make([]uint64, words),
	}
}

// Test reports whether bit i is set.
// Out-of-range indices return false.
func (b *BitSet) Test(i uint64) bool {
	if i >= b.length {
		return false
	}
	word := i / wordSize
	bit := i % wordSize
	mask := uint64(1) << bit
	return b.set[int(word)]&mask != 0
}

// Set marks bit i as set.
// If i is out of range, Set silently does nothing.
func (b *BitSet) Set(i uint64) {
	if i >= b.length {
		return
	}
	word := i / wordSize
	bit := i % wordSize
	mask := uint64(1) << bit
	b.set[int(word)] |= mask
}
