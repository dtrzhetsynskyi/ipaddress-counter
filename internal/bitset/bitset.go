// Package bitset provides a simple implementation of bitsets using slice of 64bit words
package bitset

const wordSize = uint64(64)

// BitSet represents a fixed-size bitmap storing length bits.
// Bits are addressed by index in the range [0, length).
type BitSet struct {
	length uint64
	set    []uint64
}

// New returns a BitSet large enough to store length bits.
// All bits are initially unset.
//
// The BitSet is fixed in size; attempts to Set or Test bits
// outside the range [0, length) are ignored.
func New(length uint64) *BitSet {
	words := int(length/wordSize + 1)

	return &BitSet{
		length: length,
		set:    make([]uint64, words),
	}
}

// Test reports whether bit i is set.
// If i is outside the valid range, Test returns false.
func (b *BitSet) Test(i uint64) bool {
	if i >= b.length {
		return false
	}

	word := i / wordSize
	bit := i % wordSize
	mask := uint64(1) << bit

	return b.set[int(word)]&mask != 0
}

// Set marks bit i as present in the BitSet.
// If i is outside the valid range, Set does nothing.
func (b *BitSet) Set(i uint64) {
	if i >= b.length {
		return
	}

	word := i / wordSize
	bit := i % wordSize
	mask := uint64(1) << bit

	b.set[int(word)] |= mask
}
