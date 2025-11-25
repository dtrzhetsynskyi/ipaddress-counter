# Unique IPv4 Counter

![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?logo=go)
![Build](https://img.shields.io/badge/Build-Passing-brightgreen)
![License](https://img.shields.io/badge/License-MIT-blue)
![Platform](https://img.shields.io/badge/Platform-Linux%20%7C%20Windows%20%7C%20macOS-lightgrey)

## Problem statement
There is a txt file with ipv4 addresses, each line contains a single IPv4 address in dotted-decimal notation. Calculate the number of unique addresses. The file may be large in size.

## Problem analysis
This problem statement is a classical computational task in computer science, which is known as 'count-distinct problem' or 'cardinality estimation problem'. This problem can be solved by using deterministic or probabilistic algorithms. Probabilistic algorithms (such as Hyperloglog or linear probabilistic counter) only estimate cardinality using a lesser amount of memory, and are used for handling large amount of data, while non-deterministic algorithms count exact cardinality with a cost of increased memory and cpu consumption. 

To solve the given problem, i've chosen to implement a deterministic algorithm, based on bitset. A bitset is an array data structure that compactly stores bits. The idea is to map the ip address to integer, which is used as an index to the bit in the bitset, which defines if the given ip has been seen or not.

## Project overview
`ipcounter` is a high-performance command-line tool written in Go for counting **unique IPv4 addresses** in large text files using a deterministic algorithm based on bitsets. Each line of the input file is expected to contain a single IPv4 address in dotted-decimal notation.

**Proof of work:**

![](./assets/proof-of-work.jpg)

The project includes:

- **Linear Counter** – efficient single-threaded implementation.
- **Parallel Counter** – multi-threaded version that splits the file into byte-aligned chunks and processes them concurrently.
- **Custom IPv4 parser** – validates and converts IP strings to compact `uint32` representation.
- **Bitset-based uniqueness tracker** – zero allocations, constant-time operations, atomic CAS support for parallel mode.

Both counters implement a common interface:

```go
type Counter interface {
    CountUniqueIPv4InFile(f *os.File) (uint64, error)
}
```

## Directory layout:
```
cmd/ipcounter/          # CLI entry point
internal/ipv4/
    counter.go          # Counter interface
    counter_linear.go   # Linear counter implementation
    counter_parallel.go # Parallel counter implementation
    file_chunker.go     # File chunker for parallel counter
    parser.go           # IPv4 parser
internal/bitset/
    bitset.go           # Atomic bitset
test/
    data/               # Test files (generated or small samples)
    generator/          # Test data generator (optional)
Makefile
README.md
```

## Installation
Requirements:
```
Go 1.21+
(Optional) make
(Optional) golangci-lint for make lint
```

## Build
Build using Go:
```
go build -o ipcounter ./cmd/ipcounter
```

Build using Make:
```
make build
```

## CLI Usage
Running:
```go
./ipcounter [flags] <filename>

Flags:
  -w, --workers int     Number of workers (0 = auto, 1 = linear, >1 = parallel)
  -b, --buffer int      Buffer size per worker in megabytes
```

Useful Makefile commands:
```
make build             # Build binary
make run ARGS="..."    # Run with CLI arguments
make lint              # Run golangci-lint
make test              # Run unit tests
make bench             # Run benchmarks
make tidy              # go mod tidy
make clean             # Remove binary
make testdata-small    # Generate small test file
make testdata-medium   # Generate medium test file
make testdata-big      # Generate large test file
```

## Algorithms

### Linear Counter

The linear counter is a straightforward implementation:
1. Wraps the input file in a buffered reader.
2. Reads each line once.
3. Trims newline characters.
4. Parses the IPv4 string into a compact uint32.
5. Updates a non-atomic bitset (TestAndSet).

It has the lowest overhead and is ideal for small/medium files.

Run Linear Counter:
```go
./ipcounter -w 1 -b 16 <filename>
```

Complexity:
```
Time              |    O(N), where N = number of lines
Space Complexity  |    2^32 bits ~ 512 MB (bitset for all IPv4 addresses)
```

### Parallel Counter

The parallel counter uses several workers:

1. file_chunker.go divides the file into line-aligned chunks.
2. Each worker processes a chunk using io.SectionReader to restrict reads.
3. Lines are parsed with the same IPv4 parser.
4. Uniqueness is tracked with an atomic bitset (TestAndSetAtomic) shared across workers.
4. Worker results are aggregated at the end.

This reduces wall-clock time significantly for large files.

Run Parallel Counter:
```go
./ipcounter -w 4 -b 16 ips.txt
```

Complexity:
```
Time              | O(N / W) ideally, where W = number of workers
Space Complexity  | 2^32 bits ~ 512 MB (shared bitset), O(W) minor additional cost
```

## Perfomance
| File Size | Lines | Mode     | Workers | Buffer  | Time   
|----------:|-------:|----------|---------|--------|--------
| small.txt | 10,000 | Linear   | 1       | 8 MB   | 0.04s  
| small.txt | 10,000 | Parallel | 4       | 8 MB   | 0.03s  
| medium.txt | 1,000,000 | Linear | 1     | 16 MB  | 0.56s   
| medium.txt | 1,000,000 | Parallel | 4    | 16 MB | 0.29s  
| large.txt | 10,000,000 | Linear | 1    | 16 MB  | 1.3s    
| large.txt | 10,000,000 | Parallel | 8   | 16 MB | 0.43s
| ip_addresses.txt| 8,000,000,000 | Linear | 1 | 16 MB | 212s
| ip_addresses.txt| 8,000,000,000 | Parallel | 16 | 16 MB | 35s

**Test environment**  
CPU: 13th Gen Intel(R) Core(TM) i7-13700HX 24 cores
RAM: 8 gigabytes
Disk: NVMe SSD  
Go: go 1.22.2 linux/amd64  
OS: Linux 6.6

**Methodology**  
Times measured using `/usr/bin/time -f "%E"` on warm cache.  
Each run averaged over 3 executions.

## Possible Improvements

- Per-worker bitsets + merge phase: Reduce atomic contention at the cost of increased memory.
- Roaring bitmap: Use a compressed data structure if addresses are sparse.
- Memory-mapped IO (mmap): Avoid kernel/user space copies.
- More flexible parser: Support trimming spaces, ignoring blank lines, or strict/lenient modes.
- Worker pool scheduling: Useful for very large worker counts.
- Streaming metrics: Uniqueness rate, invalid rate, lines/sec.