package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"
)

func strLenWorks(l int, barcode string) bool {
	positionMap := map[int]rune{}

	for i, c := range barcode {
		if c == '?' {
			continue
		}
		// two different colors can't share the same instruction
		if val, ok := positionMap[i%l]; ok && val != c {
			return false
		}
		positionMap[i%l] = c
	}
	// if not ended early then the length is valid for this barcode
	return true
}

func shortestLen(barcode string) int {
	for l := 1; l <= len(barcode); l++ {
		if strLenWorks(l, barcode) {
			return l
		}
	}
	return 0 // only reached for an empty barcode
}

func main() {
	start := time.Now()
	data, err := os.ReadFile("4.txt")
	if err != nil {
		log.Fatal(fmt.Errorf("reading 4.txt: %w", err))
	}
	barcodes := strings.Fields(string(data))

	// Part 1 problem:
	// printer charges money per instruction and not based on the
	// length of the barcode being printed.
	// Each instruction consists of a single color, and once you push "print",
	// it will repeat that list of instructions until it has
	// produced a barcode of the desired length
	// Thus, give it the shortest list of instructions necessary

	requiredInstructions := 0
	for _, barcode := range barcodes {
		requiredInstructions += shortestLen(barcode)
	}

	fmt.Println("part 1 sln: ", requiredInstructions)

	// Part 2 problem:
	//  Actually it's simply 1 long barcode
	requiredInstructions = shortestLen(strings.Join(barcodes, ""))

	fmt.Println("part 2 sln: ", requiredInstructions)
	fmt.Printf("Total elapsed: %v\n", time.Since(start))
}
