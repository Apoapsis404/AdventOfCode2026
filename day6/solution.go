package main

import (
	"bufio"
	"container/list"
	"fmt"
	"maps"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	fmt.Println("Hello, Day6!")
	start := time.Now()
	defer func() {
		fmt.Printf("Program took %s\n", time.Since(start))
	}()
	puzzle_file := os.Args[1]
	// exInp := []string{"7-8", "6-9,8", "1-4,6", "5-7,6,2", "9-2,4", "3-1", "8-3"}
	nexInp := readInputFile(puzzle_file)
	grid := parseInput(nexInp)
	// fmt.Println(grid, biggest)
	fmt.Println("\nResult:", findCenter(grid))
}

type qElem struct {
	val int
	x   int
	y   int
}

func findCenter(grid map[int][]int) int {
	corner := findFirstCorner(grid)
	fmt.Println("Corner:", corner, grid[corner])
	row := make([]int, 0)
	firstRow := make([]int, 0)
	firstRow = append(firstRow, corner)

	seen := make(map[int]bool)
	seen[corner] = true
	seen[grid[corner][0]] = true

	q := list.New()
	q.PushBack(grid[corner][0])
	for q.Front() != nil {
		front := q.Front()
		q.Remove(front)
		fVal := front.Value.(int)
		seen[fVal] = true
		if len(grid[fVal]) != 3 {
			if len(grid[fVal]) == 2 {
				firstRow = append(firstRow, fVal)
			}
			continue
		}
		firstRow = append(firstRow, fVal)

		for _, val := range grid[front.Value.(int)] {
			if seen[val] {
				continue
			}
			if len(grid[val]) == 4 {
				fmt.Printf("Got inner val %v, from %v\n", val, front.Value.(int))
				row = append(row, val)
			}
			q.PushBack(val)
		}

	}

	fmt.Println("Row:", row, "len(row):", len(row))

	q = list.New()
	for i, val := range row {
		q.PushBack(qElem{
			val: val,
			x:   i + 2,
			y:   2,
		})
	}

	res := 0

	width := len(row) + 2
	center := width/2 + 1

	for q.Front() != nil {
		front := q.Front()
		q.Remove(front)
		fVal := front.Value.(qElem).val
		fx := front.Value.(qElem).x
		fy := front.Value.(qElem).y
		// if fx == 2 {
		// 	fmt.Printf("\n\n")
		// }
		if fx == center && fy == center {
			// 	fmt.Printf("[%04d] ", fVal)
			fmt.Println("Found the center!!!!")
			res = fVal
			// return fVal
		} else {
			// 	fmt.Printf("%04d ", fVal)
		}
		for _, val := range grid[fVal] {
			if !seen[val] && len(grid[val]) != 3 {
				// fmt.Println("Adding to queue:", val)
				// if fx == center && fy+1 == center {
				// 	return val
				// }
				seen[val] = true
				q.PushBack(qElem{
					val: val,
					x:   fx,
					y:   fy + 1,
				})
			}
		}
	}
	fmt.Printf("\n\nFirstRow: %04d len(firstrow): %v\n", firstRow, len(firstRow))

	return res
}

/*
Corner: 531, Center: 500
Corner: 309, Center: 1297
Corner: 1285, Center: 1328
Corner: 1120, Center: 444
*/

// func findCorner(grid map[int][]int) int {
// 	for key := range maps.Keys(grid) {
// 		if len(grid[key]) == 2 {
// 			return key
// 		}
// 	}
// 	return -1
// }

func findFirstCorner(grid map[int][]int) int {
	for key := range maps.Keys(grid) {
		if len(grid[key]) == 2 {
			return key
		}
	}
	return -1
}

func readInputFile(filename string) []string {
	f, err := os.Open(filename)
	if err != nil {
		panic(err)
	}

	lines := make([]string, 0)

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		lines = append(lines, line)
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return lines
}

func parseInput(inp []string) map[int][]int {
	connections := make(map[int][]int)
	for _, s := range inp {
		split := strings.Split(s, "-")
		key, err := strconv.Atoi(split[0])

		if err != nil {
			panic(err)
		}

		for _, r := range strings.Split(split[1], ",") {
			val, err := strconv.Atoi(r)
			if err != nil {
				panic(err)
			}
			// if !slices.Contains(connections[key], val) {
			connections[key] = append(connections[key], val)
			// }
			// if !slices.Contains(connections[val], key) {
			connections[val] = append(connections[val], key)
			// }
		}

	}
	return connections
}
