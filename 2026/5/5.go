package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"
)

func greaterThanFourDigits(number int) bool {
	return len(strconv.Itoa(number)) > 4
}

// pressButton returns the number shown after pressing one button.
func pressButton(number int, button string) (int, error) {
	// [9] [*9] [/2] [1->9] [oct] [bksp]
	switch {
	case strings.HasPrefix(button, "*"):
		num, err := strconv.Atoi(button[1:])
		if err != nil {
			return 0, fmt.Errorf("parsing button %q: %w", button, err)
		}
		return number * num, nil
	case strings.HasPrefix(button, "/"):
		num, err := strconv.Atoi(button[1:])
		if err != nil {
			return 0, fmt.Errorf("parsing button %q: %w", button, err)
		}
		return number / num, nil
	case button == "oct":
		return strconv.Atoi(strconv.FormatInt(int64(number), 8))
	case button == "bksp":
		return number / 10, nil
	case strings.Contains(button, "->"):
		from, to, _ := strings.Cut(button, "->")
		return strconv.Atoi(strings.ReplaceAll(strconv.Itoa(number), from, to))
	default:
		return strconv.Atoi(strconv.Itoa(number) + button)
	}
}

func calculateNumber(button1, button2, button3 string, numbersReached map[int]bool) {
	number := 0

	for _, button := range []string{button1, button2, button3} {
		var err error
		number, err = pressButton(number, button)
		if err != nil {
			return
		}
		numbersReached[number] = true
	}
}

func main() {
	start := time.Now()
	data, err := os.ReadFile("5.txt")
	if err != nil {
		log.Fatal(fmt.Errorf("reading 5.txt: %w", err))
	}
	var buttons []string
	for _, b := range strings.Fields(string(data)) {
		buttons = append(buttons, strings.Trim(b, "[]"))
	}

	numbersReached := map[int]bool{}

	// Idea:
	//  Loop thru 3x, find all combinations of button presses
	//  and sum the numbers that can be reached
	for _, button1 := range buttons {
		for _, button2 := range buttons {
			for _, button3 := range buttons {
				calculateNumber(button1, button2, button3, numbersReached)
			}
		}
	}

	// Sum the numbers that can be reached via the map
	sum := 0
	for number := range numbersReached {
		sum += number
	}

	fmt.Printf("Part 1: %d\n", sum)

	// Part 2:
	//  You can press as many buttons as you want, BUT
	// As a safety feature, if a button would cause the value displayed by the screen
	// to exceed four digits, that button instead does nothing.

	numbersToExplore := []int{0}
	visited := map[int]bool{}
	p2Sum := 0

	for len(numbersToExplore) > 0 {
		number := numbersToExplore[0]
		numbersToExplore = numbersToExplore[1:]
		if greaterThanFourDigits(number) || visited[number] {
			continue
		}
		p2Sum += number
		visited[number] = true
		for _, button := range buttons {
			next, err := pressButton(number, button)
			if err != nil {
				log.Fatal(err)
			}
			numbersToExplore = append(numbersToExplore, next)
		}
	}

	fmt.Printf("Part 2: %d\n", p2Sum)
	fmt.Printf("Total elapsed: %v\n", time.Since(start))
}
