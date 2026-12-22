package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"time"
)

func main() {
	start := time.Now()
	track := "roygbv"
	colorIndex := map[byte]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}
	currentPosition := 0

	data, err := os.ReadFile("2.txt")
	if err != nil {
		log.Fatal(err)
	}
	input := bytes.TrimSpace(data)

	// Part 1
	totalDistance := 0
	for _, c := range input { // c is one byte
		newIndex := colorIndex[c]
		distance := (newIndex - currentPosition + len(colorIndex)) % len(colorIndex)
		if distance == 0 {
			distance = len(colorIndex) // "very next" waypoint of the same color is a full lap ahead
		}
		totalDistance += distance
		currentPosition = newIndex
	}
	fmt.Println("part 1 sln: ", totalDistance)
	fmt.Printf("Elapsed: %v\n", time.Since(start))

	// Part 2
	// Best order: all reds, then v, b, g, y, o. Repeats cost a full lap (6), and each
	// color change loses one per step backward, totaling the arc back to the lowest color present.
	counter := map[byte]int{}
	for _, c := range input {
		counter[c]++
	}

	maxDistance := len(track) * len(input)
	for i := 1; i < len(track); i++ {
		if counter[track[i]] > 0 {
			maxDistance -= len(track) - i
			break
		}
	}
	fmt.Println("part 2 sln: ", maxDistance)
	fmt.Printf("Elapsed: %v\n", time.Since(start))
}
