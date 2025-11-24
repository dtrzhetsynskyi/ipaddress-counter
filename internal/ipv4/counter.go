package ipv4

import "os"

// Counter defines the common interface implemented by all IPv4 counting
// strategies (e.g., linear and parallel counters). Implementations are
// responsible for scanning the provided file, extracting IPv4 addresses
// in dotted-decimal notation (one per line), and returning the number of
// unique addresses encountered.
//
// The input must be an open, seekable *os.File. The caller is responsible
// for opening and closing the file. Implementations may use different
// internal algorithms, buffering techniques, or concurrency models, but
// the behavior from the caller's perspective is identical.
type Counter interface {
	// CountUniqueIPv4InFile processes the given file and returns the total
	// number of unique IPv4 addresses contained within it, or an error
	// if the file cannot be read or an address cannot be parsed.
	CountUniqueIPv4InFile(f *os.File) (uint64, error)
}
