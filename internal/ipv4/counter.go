package ipv4

import "os"

// Counter is implemented by types that can count unique IPv4 addresses in a file.
type Counter interface {
	// CountUniqueIPv4InFile scans the given seekable file and returns
	// the number of unique IPv4 addresses it contains.
	CountUniqueIPv4InFile(f *os.File) (uint64, error)
}
