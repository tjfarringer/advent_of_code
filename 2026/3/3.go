package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"time"
)

func main() {
	start := time.Now()
	file, err := os.Open("3.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	// Build grid
	scanner := bufio.NewScanner(file)
	var grid [][]string
	// Read each line from the file
	for scanner.Scan() {
		line := scanner.Text()
		var lineEntries []string
		for _, r := range line {
			lineEntries = append(lineEntries, string(r))
		}
		grid = append(grid, lineEntries)
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(fmt.Errorf("reading 3.txt: %w", err))
	}

	// Helper function to check if a cell is a hash mark
	isHash := func(r, c int) bool {
		return r >= 0 && r < len(grid) && c >= 0 && c < len(grid[r]) && grid[r][c] == "#"
	}

	// Part 1
	totalSquares := 0

	// First iterate and find the top left corner
	for row := 0; row < len(grid); row++ {
		for col := 0; col < len(grid[row]); col++ {
			if isHash(row, col) {
				// Check the remaining corners using a fixed size increment
				for size := 1; row+size < len(grid) && col+size < len(grid[row]); size++ {
					if isHash(row, col+size) &&
						isHash(row+size, col) &&
						isHash(row+size, col+size) {
						// Now we know it's a square, so increment the count;
						totalSquares++
					}
				}
			}
		}
	}

	fmt.Println("part 1 sln: ", totalSquares)
	fmt.Printf("Part 1 elapsed: %v\n", time.Since(start))

	// Part 2
	rotatedSquares := 0
	for row := range grid {
		for col := range grid[row] {
			if !isHash(row, col) {
				continue
			}
			// (sideDown, sideRight) is one side of the square; rotating it 90 degrees gives the next side, (sideRight, -sideDown).
			// Only one side of any square has sideDown >= 0 and sideRight > 0, so each is counted once.
			for sideDown := 0; row+sideDown < len(grid); sideDown++ {
				for sideRight := 1; col+sideRight < len(grid[row]); sideRight++ {
					if isHash(row+sideDown, col+sideRight) &&
						isHash(row+sideRight, col-sideDown) &&
						isHash(row+sideDown+sideRight, col+sideRight-sideDown) {
						rotatedSquares++
					}
				}
			}
		}
	}

	fmt.Println("part 2 sln: ", rotatedSquares)
	fmt.Printf("Total elapsed: %v\n", time.Since(start))
}
