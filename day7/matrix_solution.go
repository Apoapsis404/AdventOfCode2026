package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	fmt.Println("Hello, day7 part2")
	start := time.Now()
	defer func() {
		fmt.Printf("Program took %s\n", time.Since(start))
	}()
	inp := readInputFile(os.Args[1])
	idx := getNodeIndices(inp)
	matrix := instructionMatrix(idx, inp)
	for _, row := range matrix {
		fmt.Println(row)
	}
	solve(matrix)
	fmt.Println("\nReduced matrix:")
	for _, row := range matrix {
		fmt.Println(row)
	}
	target := "X"
	fmt.Printf("\nFinding %s:\n", target)
	for _, row := range matrix {
		if row[idx[target]] == 1 {
			fmt.Println(row)
		}
	}
}

func getXY(s string) (float64, float64) {
	xy := strings.Split(s, ",")
	x, err := strconv.ParseFloat(xy[0], 64)
	if err != nil {
		panic(err)
	}
	y, err := strconv.ParseFloat(xy[1], 64)
	if err != nil {
		panic(err)
	}
	return x, y
}

func solve(matrix [][]float64) {
	for col, row := 0, 0; col < len(matrix[0])-2 && row < len(matrix); {
		pivotRow := findPivotRow(&matrix, row, &col)
		if pivotRow == -1 {
			return
		}
		matrix[row], matrix[pivotRow] = matrix[pivotRow], matrix[row]
		gaussianElimination(&matrix, row, col)
		row++
		col++
	}
}

// func gaussianElimination(matrix *[][]float64, pivotRow, startCol int) {
// 	//Normalize pivot row
// 	pivotVal := (*matrix)[pivotRow][startCol]
// 	for col := startCol; col < len((*matrix)[pivotRow]); col++ {
// 		(*matrix)[pivotRow][col] /= pivotVal
// 	}

//	for row := 0; row < len(*matrix); row++ {
//		if (*matrix)[row][startCol] == 0 || math.Abs((*matrix)[row][startCol]) < 1e-9 {
//			continue
//		}
//		factor := (*matrix)[pivotRow][startCol]
//		for col := startCol; col < len((*matrix)[row]); col++ {
//			(*matrix)[row][col] -= factor * (*matrix)[pivotRow][col]
//		}
//	}
func gaussianElimination(matrix *[][]float64, pivotRow, startCol int) {
	pivotVal := (*matrix)[pivotRow][startCol]
	for col := startCol; col < len((*matrix)[pivotRow]); col++ {
		(*matrix)[pivotRow][col] /= pivotVal
	}

	for row := 0; row < len(*matrix); row++ {
		if row == pivotRow || math.Abs((*matrix)[row][startCol]) < 1e-9 {
			continue
		}
		// Since (*matrix)[pivotRow][startCol] is now guaranteed to be 1:
		factor := (*matrix)[row][startCol]
		for col := startCol; col < len((*matrix)[row]); col++ {
			(*matrix)[row][col] -= factor * (*matrix)[pivotRow][col]
		}
	}
}

func findPivotRow(matrix *[][]float64, startRow int, col *int) int {
	pivotRow := 0
	largest := float64(0)
	for row := startRow; row < len(*matrix); row++ {
		if math.Abs((*matrix)[row][*col]) > largest {
			pivotRow = row
			largest = math.Abs((*matrix)[row][*col])
		}
	}
	// skip row if it only contains zeros
	if largest < 1e-9 {
		(*col)++
		if *col >= len((*matrix)[0])-2 {
			return -1
		}
		return findPivotRow(matrix, startRow, col)
	}

	return pivotRow
}

func instructionMatrix(idx map[string]int, input []string) [][]float64 {
	matrix := make([][]float64, 0)
	N := len(idx)
	for _, line := range input {
		row := make([]float64, N+2)
		parts := strings.Split(line, " ")
		if parts[2] == "at" {
			// A is at x,y instruction
			x, y := getXY(parts[3])
			row[idx[parts[0]]] = 1
			row[N] = x
			row[N+1] = y
		} else if parts[3] == "from" {
			// A is +dx,+dy from B instruction
			dx, dy := getXY(parts[2])
			row[idx[parts[0]]] = 1
			row[idx[parts[4]]] = -1
			row[N] = dx
			row[N+1] = dy
		} else if parts[2] == "between" {
			// A is between B and C instruction
			row[idx[parts[0]]] = 2
			row[idx[parts[3]]] = -1
			row[idx[parts[5]]] = -1
			row[N] = 0
			row[N+1] = 0
		} else {
			panic(fmt.Sprintf("invalid instruction: %v", line))
		}

		matrix = append(matrix, row)
	}
	return matrix
}

func getNodeIndices(input []string) map[string]int {
	idx := make(map[string]int)
	i := 0
	var n string
	for _, s := range input {
		parts := strings.Split(s, " ")
		n = parts[0]
		if _, exists := idx[n]; !exists {
			idx[n] = i
			i++
		}
		if parts[2] != "at" {
			if parts[2] == "between" {
				n = parts[3]
				if _, exists := idx[n]; !exists {
					idx[n] = i
					i++
				}
				n = parts[5]
				if _, exists := idx[n]; !exists {
					idx[n] = i
					i++
				}
			} else {
				n = parts[4]
				if _, exists := idx[n]; !exists {
					idx[n] = i
					i++
				}
			}
		}
	}
	return idx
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

/*
	for i, r := range matrix {
		fmt.Printf("%02d, [", i)
		for _, c := range r {
			fmt.Printf("%.2f ", c)
		}
		fmt.Printf("]\n")
	}
*/
