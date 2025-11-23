package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/dtrzhetsynskyi/ipcounter/internal/ipv4"
)

func main() {
	filePath := flag.String("file", "", "Path to input file (default: stdin)")
	flag.Parse()

	var r *os.File
	var err error

	if *filePath == "" {
		r = os.Stdin
	} else {
		r, err = os.Open(*filePath)
		if err != nil {
			log.Fatal(err)
		}
		defer r.Close()
	}

	count, err := ipv4.CountUniqueIPv4(r)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(count)
}
