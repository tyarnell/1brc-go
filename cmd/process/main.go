package main

import (
	"flag"
	"fmt"
	"runtime"

	"brc-go"
)

func main() {
	input := flag.String("input", "data/measurements.txt", "measurement input file")
	output := flag.String("output", "data/output.txt", "result output file")
	workers := flag.Int("workers", runtime.NumCPU(), "number of parallel workers")
	flag.Parse()

	if err := brc.ProcessFile(*input, *output, *workers); err != nil {
		panic(err)
	}
	fmt.Printf("Results written to %s.\n", *output)
}
