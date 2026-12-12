package main

import (
	"bufio"
	"container/list"
	"fmt"
	"maps"
	"math"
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
	// puzzle_file := os.Args[1]
	// nexInp := readInputFile(puzzle_file)
	// grid := parseInput(nexInp)
	// corners := findCorners(grid)
	// for _, corner := range corners {
	// 	constructGrid(corner, grid)
	// 	// findCenter(corner, grid)
	// }
	// 1-2026: 26, 2-2026: 21, 3-2026: 30
	// constructGrid(531, grid)
	// beacons := findDeltas([]Coord{
	// 	{
	// 		x: 47,
	// 		y: 30,
	// 	},
	// 	{
	// 		x: 29,
	// 		y: 59,
	// 	},
	// 	{
	// 		x: 56,
	// 		y: 35,
	// 	},
	// })
	beacons := []Beacon{
		{
			x:    47,
			y:    30,
			dist: 26,
		},
		{
			x:    29,
			y:    59,
			dist: 21,
		},
		{
			x:    56,
			y:    35,
			dist: 30,
		},
	}
	trilaterateManhattan(beacons, 41)
}

type qElem struct {
	val int
	x   int
	y   int
}

type Coord struct {
	x int
	y int
}

func manhattanDistance(c1, c2 Coord) int {
	return int(math.Abs(float64(c1.x-c2.x)) + math.Abs(float64(c1.y-c2.y)))
}

type Beacon struct {
	x    int
	y    int
	dist int
}

func trilaterateManhattan(beacons []Beacon, gridSize int) []Coord {
	uMin := -math.MaxInt
	uMax := math.MaxInt
	vMin := -math.MaxInt
	vMax := math.MaxInt

	for _, b := range beacons {
		ui := b.x + b.y
		vi := b.x - b.y

		uMin = max(uMin, ui-b.dist)
		uMax = min(uMax, ui+b.dist)
		vMin = max(vMin, vi-b.dist)
		vMax = min(vMax, vi+b.dist)
	}

	if uMin > uMax || vMin > vMax {
		fmt.Println("No solution!!")
		return nil
	}

	type Tuple struct {
		u int
		v int
	}

	candidates := make([]Tuple, 0)
	for u := uMin; u < uMax; u++ {
		candidates = append(candidates, Tuple{u, vMin})
		candidates = append(candidates, Tuple{u, vMax})
	}

	for v := vMin; v < vMax; v++ {
		candidates = append(candidates, Tuple{uMin, v})
		candidates = append(candidates, Tuple{uMax, v})
	}

	valid_points := make([]Coord, 0)
	for _, t := range candidates {
		if (t.u+t.v)%2 != 0 {
			continue
		}

		x := (t.u + t.v) / 2
		y := (t.u - t.v) / 2

		if x < 0 || x >= gridSize || y < 0 || y >= gridSize {
			continue
		}

		isExactMatch := true
		for _, b := range beacons {
			if int(math.Abs(float64(x-b.x))+math.Abs(float64(y-b.y))) != b.dist {
				isExactMatch = false
				break
			}
		}

		if isExactMatch {
			valid_points = append(valid_points, Coord{x, y})
		}
	}
	fmt.Println(valid_points, len(valid_points))
	return valid_points
}

func findDeltas(coords []Coord) []Beacon {
	res := make([]Beacon, 0)
	for i, c := range coords {
		if i == 3 {
			break
		}
		res = append(res, Beacon{
			x:    c.x,
			y:    c.y,
			dist: manhattanDistance(c, coords[3]),
		})
	}
	return res
}

func constructGrid(corner int, connections map[int][]int) {
	fmt.Println("Corner:", corner)

	placed := make(map[int]bool)
	size := int(math.Sqrt(float64(len(connections))))
	grid := make([][]int, size)
	for i := range grid {
		grid[i] = make([]int, size)
	}

	placed[corner] = true
	grid[0][0] = corner

	firstEdge := connections[corner][0]
	placed[firstEdge] = true
	grid[0][1] = firstEdge

	firstEdgeNode := func(node int) int {
		for _, j := range connections[node] {
			if len(connections[j]) != 4 && !placed[j] {
				return j
			}
		}
		return node
	}
	firstNotPlaced := func(node int) int {
		for _, j := range connections[node] {
			if !placed[j] {
				return j
			}
		}
		return node
	}

	for x := 2; x < size; x++ {
		prev := grid[0][x-1]

		nextPiece := firstEdgeNode(prev)
		placed[nextPiece] = true
		grid[0][x] = nextPiece
	}

	for y := 1; y < size; y++ {
		for x := 0; x < size; x++ {
			topNeighbour := grid[y-1][x]
			nextPiece := firstNotPlaced(topNeighbour)
			placed[nextPiece] = true
			grid[y][x] = nextPiece
		}
	}

	coords := make([]Coord, 4)

	for i, row := range grid {
		for j, n := range row {
			if n == 1 { //} && (j != 47 && i != 30) {
				// fmt.Printf("\n1 is at the wrong spot: [%v, %v]\n", j, i)
				coords[0] = Coord{
					x: j,
					y: i,
				}
				// return
			}
			if n == 2 { //&& (j != 29 && i != 59) {
				// fmt.Printf("\n2 is at the wrong spot: [%v, %v]\n", j, i)
				coords[1] = Coord{
					x: j,
					y: i,
				}
				// return
			}
			if n == 3 { //&& (j != 56 && i != 30) {
				// fmt.Printf("\n3 is at the wrong spot: [%v, %v]\n", j, i)
				coords[2] = Coord{
					x: j,
					y: i,
				}
				// return
			}
			if n == 2026 {
				coords[3] = Coord{
					x: j,
					y: i,
				}
				fmt.Printf("2026 is at: [%v, %v]\n", j, i)
			}
		}
	}

	beacons := findDeltas(coords)
	fmt.Println(beacons)
	possible := trilaterateManhattan(beacons, size)
	fmt.Println()
	for i, row := range grid {
		for j, n := range row {
			highlight := false
			for _, _ = range possible {
				if j == 29 && i == 14 {
					highlight = true
					break
				}
				if n == 1 || n == 2 || n == 3 {
					highlight = true
					break
				}
			}
			if highlight {
				fmt.Printf("[%04d] ", n)
			} else {
				fmt.Printf("%04d ", n)
			}
		}
		fmt.Println()
	}
}

func checkCorrectOrientation(corner int, grid map[int][]int) {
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
				// fmt.Printf("Got inner val %v, from %v\n", val, front.Value.(int))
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
	var res string

	for q.Front() != nil {
		front := q.Front()
		q.Remove(front)
		fVal := front.Value.(qElem).val
		fx := front.Value.(qElem).x
		fy := front.Value.(qElem).y

		// if fVal == 7 {
		// 	fmt.Printf("7 is at: [%02d, %02d]\n", fx, fy)
		// }

		// if fVal == 18 {
		// 	fmt.Printf("18 is at: [%02d, %02d]\n", fx, fy)
		// }

		if fVal == 2026 {
			res = fmt.Sprintf("2026 is at: [%02d, %02d]\n", fx, fy)
		}

		if fVal == 1 {
			if fx != 47+1 || fy != 30+1 {
				fmt.Printf("1 is at the wrong position! [%02d, %02d]\n", fx-1, fy-1)
				// return
			}
		}
		if fVal == 2 {
			if fx != 29+1 || fy != 59+1 {
				fmt.Printf("2 is at the wrong position! [%02d, %02d]\n", fx-1, fy-1)
				// return
			}
		}
		if fVal == 3 {
			if fx != 56+1 || fy != 35+1 {
				fmt.Printf("3 is at the wrong position! [%02d, %02d]\n", fx-1, fy-1)
				// return
			}
		}

		for _, val := range grid[fVal] {
			if !seen[val] && len(grid[val]) != 3 {
				seen[val] = true
				// fmt.Printf("Putting %v on the queue, from %v\n", val, fVal)
				q.PushBack(qElem{
					val: val,
					x:   fx,
					y:   fy + 1,
				})
			}
		}
	}
	// fmt.Printf("\n\nFirstRow: %04d len(firstrow): %v\n", firstRow, len(firstRow))
	fmt.Print(res)
}

func findCenter(corner int, grid map[int][]int) int {
	fmt.Println("Corner:", corner, grid[corner])
	row := make([]int, 0)
	firstRow := make([]int, 0)
	firstRow = append(firstRow, corner)

	seen := make(map[int]bool)
	seen[corner] = true
	seen[grid[corner][1]] = true

	q := list.New()
	q.PushBack(grid[corner][1])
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
				// fmt.Printf("Got inner val %v, from %v\n", val, front.Value.(int))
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
			fmt.Println(fVal)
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

func findCorners(grid map[int][]int) []int {
	corners := make([]int, 0)
	for key := range maps.Keys(grid) {
		if len(grid[key]) == 2 {
			corners = append(corners, key)
		}
	}
	return corners
}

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
