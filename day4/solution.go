package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"time"
)

func main() {
	fmt.Println("Hello, Day4")

	start := time.Now()
	defer func() {
		fmt.Printf("Program took %s\n", time.Since(start))
	}()

	res := 0
	// res += findShortestPattern([]rune("??bg?v??"))
	// fmt.Printf("\n\n\n")
	// res += findShortestPattern([]rune("o??v???y"))
	// fmt.Printf("\n\n\n")
	// res += findShortestPattern([]rune("rgbrgbrgbr"))
	// fmt.Printf("\n\n\n")
	// res += findShortestPattern([]rune("?rv"))
	// fmt.Printf("\n\n\n")
	// res += findShortestPattern([]rune("??b?????"))
	// fmt.Printf("\n\n\n")
	// res += findShortestPattern([]rune("???"))

	// fmt.Printf("\n\n\n")
	// res += findShortestPattern([]rune("bb?g"))
	// fmt.Printf("\n\n\n")
	// res += findShortestPattern([]rune("??o???r???g"))

	// fmt.Println(checkMatching([]rune("rgo"), []rune("??o???r???g")))

	// grid := readInputFile("puzzle_input.txt")
	grid := readInputFile("puzzle_input_part2.txt")

	for _, row := range grid {
		res += findShortestPattern(row)
	}

	fmt.Printf("The sum was %v\n", res)
}

func readInputFile(filename string) [][]rune {
	f, err := os.Open(filename)
	if err != nil {
		panic(err)
	}

	var grid [][]rune

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		grid = append(grid, []rune(line))
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return grid
}

/*
When meeting a '?':
	search with a step size of len(pattern) at that point and find first non '?' character
	when first non '?' is found, check with same step size if this is valid for the rest of the barcode
	if it is then that is the correct character, if not then increase the step size by 1
*/

func findShortestPattern(full []rune) int {
	shortest := math.MaxInt

	for i := 1; i < len(full); i++ {
		res := findPattern(full, i)
		if res == 0 {
			// fmt.Printf("The pattern for step size %v does not exist!\n", i)
			continue
		}
		// fmt.Printf("The pattern for size %v, is of length %v\n", i, res)
		shortest = min(shortest, res)

		if shortest <= i {
			break
		}

	}
	// fmt.Printf("The shortest pattern found was of length: %v\n", shortest)
	return shortest
}

func findPattern(full []rune, size int) int {
	var pattern []rune
	i := 0

	for !checkMatching(pattern, full) {
		// fmt.Printf("Current char at pos %v is %c, step size is %v\n", i, full[i], size)

		pattern = append(pattern, full[i])
		if full[i] == '?' {
			solved := solveQuestionMark(full, i, size)
			if solved == 0 {
				return 0
			}

			pattern[i] = solved
		} else {
			pattern[i] = full[i]
			// size = max(len(pattern), size)
		}
		// fmt.Printf("Current pattern: %s\n\n", string(pattern))
		i++

	}
	// fmt.Printf("The pattern for \"%s\" is: \"%s\"\n", string(full), string(pattern))
	return len(pattern)
}

func solveQuestionMark(full []rune, i, stepSize int) rune {
	solved := rune(0)
	n := i + stepSize

	for n < len(full) && full[n] == '?' {
		// fmt.Printf("Pos %v is '?' so checking next\n", n)
		n += stepSize
	}
	if n >= len(full) {
		return 'r'
	}

	// fmt.Printf("Found non '?' char '%c' at pos %v\n", full[n], n)

	solved = full[n]

	for k := n; k < len(full); k += stepSize {
		// fmt.Printf("Checking if char, at pos %v, is '?' or '%c'\n", k, solved)
		if full[k] != '?' && full[k] != solved {
			// fmt.Printf("It was not! It was '%c', increasing stepsize\n", full[k])
			return 0
		}
	}
	return solved
}

func checkMatching(sub, full []rune) bool {
	if sub == nil {
		return false
	}

	for i, c := range full {
		if c == '?' {
			continue
		}
		if sub[i%len(sub)] != c {
			return false
		}
	}

	return true
}
