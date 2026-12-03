package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	grid := readInputFile("puzzle_input.txt")
	for i, row := range grid {
		fmt.Printf("%v: %c\n", i, row)
	}
	// solve(grid)
	solvePart2(grid)
	// fmt.Printf("\n%c\n", grid[6][2])
	// res := findSquaresWithRotation(grid, 2, 0)
	// fmt.Println(res)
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

func solvePart2(grid [][]rune) {
	squares := 0
	//Finding left corners
	for i, row := range grid {
		for j := 0; j < len(row)-1; j++ {
			//Found left corner
			if row[j] == '#' {
				// fmt.Printf("Found potential first corner: [%v, %v]\n", i, j)
				squares += findSquaresWithRotation(grid, i, j)
			}
		}
	}

	fmt.Printf("There are %v squares in the grid", squares)

}

/*
Finding potential second corner of square
Denoting the difference in row and col as a and b
Finding third corner from second by offseting the second corner by x=-b and y=a
Finding fourth corner from second by offseting the second corner by x=-b-a and y=a-b
*/
func findSquaresWithRotation(grid [][]rune, i, j int) int {
	squares := 0
	for row := i; row < len(grid[i]); row++ {
		for col := j + 1; col < len(grid[row]); col++ {
			//Found second corner
			if grid[row][col] == '#' {
				// a and b are offsets
				a := col - j
				b := row - i

				// fmt.Printf("Found second corner: [%v, %v]\n", row, col)
				// fmt.Printf("a and b: [%v, %v]\n", a, b)

				third_x := col - b
				third_y := row + a

				fourth_x := third_x - a
				fourth_y := third_y - b
				// fmt.Printf("Third corner should be: [%v, %v]\n", third_x, third_y)
				// fmt.Printf("Fourth corner should be: [%v, %v]\n", fourth_x, fourth_y)

				if !(third_x >= 0 && third_y >= 0 && third_x < len(grid[i]) && third_y < len(grid)) {
					// fmt.Printf("Potential third corner: [%v, %v] is out of bounds\n", third_x, third_y)
					continue
				}

				if !(fourth_x >= 0 && fourth_y >= 0 && fourth_x < len(grid[i]) && fourth_y < len(grid)) {
					// fmt.Printf("Potential fourth corner: [%v, %v] is out of bounds\n", fourth_x, fourth_y)
					continue
				}

				if grid[third_y][third_x] != '#' {
					// fmt.Printf("[%v, %v] is not a corner\n", third_x, third_y)
					continue
				}

				// fmt.Printf("Found third corner: [%v, %v]\n", third_x, third_y)

				if grid[fourth_y][fourth_x] != '#' {
					// fmt.Printf("[%v, %v] is not a corner\n", fourth_x, fourth_y)
					continue
				}
				// fmt.Printf("Found fourth corner: [%v, %v]\n", fourth_x, fourth_y)
				// fmt.Println("Found square!")
				squares++
			}
		}
	}
	return squares
}
