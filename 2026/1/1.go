package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
	"time"
)

func main() {
	start := time.Now()

	file, err := os.Open("1.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	counts := make(map[int]int)

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		num, err := strconv.Atoi(line)
		if err != nil {
			log.Fatal(err)
		}
		counts[num]++
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	nums := make([]int, 0, len(counts))
	for num := range counts {
		nums = append(nums, num)
	}
	sort.Slice(nums, func(i, j int) bool {
		return counts[nums[i]] > counts[nums[j]]
	})

	largestProduct := 1
	for i := 0; i < 3 && i < len(nums); i++ {
		largestProduct *= nums[i]
	}

	smallestProduct := nums[len(nums)-1] * nums[len(nums)-2] * nums[len(nums)-3]

	// fmt.Println(counts)
	fmt.Println("Product of top 3:", largestProduct)
	fmt.Println("Product of bottom 3:", smallestProduct)
	fmt.Printf("Elapsed: %v\n", time.Since(start))

}
