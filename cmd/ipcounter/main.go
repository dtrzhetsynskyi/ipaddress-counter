package main

import (
	"flag"
	"fmt"
	"os"
	"runtime"

	"github.com/dtrzhetsynskyi/ipcounter/internal/ipv4"
)

// main is the CLI entry point for the IPv4 counter tool. It parses flags,
// validates input, opens the file, and dispatches to the parallel IPv4
// counting implementation.
//
// Usage:
//
//	./ipcounter [flags] <filename>
//
// Flags:
//
//	-w, --workers N    Number of worker threads (0 = use all CPU cores)
//	-b, --buffer  N    Buffer size in MB for reading (default: 16)
//	-v, --verbose      Enable verbose output (not yet implemented)
//
// Parallel mode is automatically selected when workers > 1.
// A buffer of (bufferMB * 1MiB) is used per worker.
func main() {
	var (
		workers  int  // number of worker goroutines
		bufferMB int  // read buffer size, in MB
		verbose  bool // enable verbose output
	)

	// Worker flags (short + long version)
	flag.IntVar(&workers, "w", 0, "number of worker threads (0 = number of CPU cores)")
	flag.IntVar(&workers, "workers", 0, "number of worker threads (0 = number of CPU cores)")

	// Buffer size flags (short + long version)
	flag.IntVar(&bufferMB, "b", 16, "buffer size for reading in MB")
	flag.IntVar(&bufferMB, "buffer", 16, "buffer size for reading in MB")

	// Verbose mode (placeholder for future progress reporting)
	flag.BoolVar(&verbose, "v", false, "enable verbose output")
	flag.BoolVar(&verbose, "verbose", false, "enable verbose output")

	flag.Parse()

	// Exactly one argument is required: the input filename.
	if flag.NArg() != 1 {
		fmt.Println("Usage: ./ipcounter [flags] <filename>")
		flag.PrintDefaults()
		os.Exit(1)
	}

	filename := flag.Arg(0)

	// Open the input file. Must be seekable for parallel mode.
	f, err := os.Open(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error opening file: %v\n", err)
		os.Exit(1)
	}
	defer f.Close()

	// If workers == 0 or negative, use all available logical cores.
	if workers <= 0 {
		workers = runtime.GOMAXPROCS(0)
	}

	// Convert MB to bytes for bufio.NewReaderSize.
	bufferSize := bufferMB * 1024 * 1024

	// Currently always using the parallel implementation.
	// workers=1 is allowed; it behaves like linear mode but same code path.
	if verbose {
		fmt.Printf("Running with %d workers, buffer=%d MB\n", workers, bufferMB)
	}

	count, err := ipv4.CountUniqueIPv4Parallel(f, workers, bufferSize)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Unique IPv4 addresses:", count)
}
