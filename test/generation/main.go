package main

import (
	"flag"
	"fmt"
	"math/rand"
	"os"
	"time"
)

func main() {
	count := flag.Int("count", 1_000_000, "Number of total lines to generate")
	output := flag.String("output", "test_data.txt", "Output file name")
	unique := flag.Int("unique", 70, "Percentage of unique IPs (0-100)")
	invalid := flag.Int("invalid", 5, "Percentage of invalid lines (0-100)")
	flag.Parse()

	if *unique < 0 || *unique > 100 {
		fmt.Println("unique must be between 0 and 100")
		os.Exit(1)
	}
	if *invalid < 0 || *invalid > 100 {
		fmt.Println("invalid must be between 0 and 100")
		os.Exit(1)
	}

	f, err := os.Create(*output)
	if err != nil {
		fmt.Printf("create output: %v\n", err)
		os.Exit(1)
	}
	defer f.Close()

	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	uniqueCount := (*count) * (*unique) / 100
	if uniqueCount == 0 {
		uniqueCount = 1
	}

	// generate unique valid IPs
	uniqueIPs := make([]string, uniqueCount)
	for i := 0; i < uniqueCount; i++ {
		uniqueIPs[i] = randomValidIP(r)
	}

	for i := 0; i < *count; i++ {
		var line string

		if r.Intn(100) < *invalid {
			line = randomInvalidIP(r)
		} else if i < uniqueCount {
			line = uniqueIPs[i]
		} else {
			line = uniqueIPs[r.Intn(uniqueCount)]
		}

		f.WriteString(line + "\n")
	}

	fmt.Printf("Generated %d lines → %s\n", *count, *output)
}

func randomValidIP(r *rand.Rand) string {
	return fmt.Sprintf(
		"%d.%d.%d.%d",
		r.Intn(256),
		r.Intn(256),
		r.Intn(256),
		r.Intn(256),
	)
}

func randomInvalidIP(r *rand.Rand) string {
	switch r.Intn(6) {
	case 0:
		return fmt.Sprintf("%d.%d.%d", r.Intn(256), r.Intn(256), r.Intn(256))
	case 1:
		return fmt.Sprintf("%d.%d.%d.%d.%d",
			r.Intn(256), r.Intn(256), r.Intn(256), r.Intn(256), r.Intn(256))
	case 2:
		return fmt.Sprintf("%d.%d.%d.%s",
			r.Intn(256), r.Intn(256), r.Intn(256), "abc")
	case 3:
		return fmt.Sprintf("%d.%d.%d.%d",
			r.Intn(256), r.Intn(256), r.Intn(256), 256+r.Intn(1000))
	case 4:
		return "   "
	default:
		return ""
	}
}
