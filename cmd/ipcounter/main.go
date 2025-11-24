package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/dtrzhetsynskyi/ipcounter/internal/ipv4"
)

type config struct {
	filename    string
	numWorkers  int
	bufferBytes int
}

func main() {
	cfg := parseConfig()

	f, err := os.Open(cfg.filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error opening file: %v\n", err)
		os.Exit(1)
	}
	defer func() {
		if err := f.Close(); err != nil {
			fmt.Fprintf(os.Stderr, "warning: failed to close file: %v\n", err)
		}
	}()

	var counter ipv4.Counter
	if cfg.numWorkers == 1 {
		counter = ipv4.NewLinearCounter(cfg.bufferBytes)
	} else {
		counter = ipv4.NewParallelCounter(cfg.numWorkers, cfg.bufferBytes)
	}

	count, err := counter.CountUniqueIPv4InFile(f)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(count)
}

func parseConfig() config {
	var (
		numWorkers int
		bufferMB   int
	)

	flag.IntVar(&numWorkers, "w", 0, "number of worker threads (0 = auto)")
	flag.IntVar(&numWorkers, "workers", 0, "number of worker threads (0 = auto)")

	flag.IntVar(&bufferMB, "b", 16, "buffer size in MB")
	flag.IntVar(&bufferMB, "buffer", 16, "buffer size in MB")

	flag.Parse()

	if flag.NArg() != 1 {
		fmt.Println("Usage: ipcounter [flags] <filename>")
		flag.PrintDefaults()
		os.Exit(1)
	}

	if bufferMB <= 0 {
		bufferMB = 16
	}

	if numWorkers < 0 {
		numWorkers = 0
	}

	return config{
		filename:    flag.Arg(0),
		numWorkers:  numWorkers,
		bufferBytes: bufferMB * 1024 * 1024,
	}
}
