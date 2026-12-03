package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	grid := readInputFile("puzzle_input.txt")
	solve(grid)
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

func solve(grid [][]rune) {
	squares := 0

	//Finding left corners
	for i, row := range grid {
		fmt.Printf("%v: %c\n", i, row)
		for j := 0; j < len(row)-1; j++ {
			//Found left corner
			if row[j] == '#' {
				squares += findSquares(grid, i, j)
			}
		}
	}

	fmt.Printf("There are %v squares in the grid", squares)
}

func findSquares(grid [][]rune, i, j int) int {
	squares := 0
	//Finding right corners
	for k := j + 1; k < len(grid[i]); k++ {
		//Found right corner
		if grid[i][k] == '#' {
			diff := k - j
			//Checking bottom left and bottom right
			if len(grid) > i+diff && grid[i+diff][j] == '#' && grid[i+diff][k] == '#' {
				squares += 1
			}
		}
	}
	return squares
}
