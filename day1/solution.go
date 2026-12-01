package main

import (
	"bufio"
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
)

func main() {
	fmt.Println("Hello, Advent of Code!")
	err := readPuzzleFileLeast()
	if err != nil {
		fmt.Println(err)
	}
}

func readPuzzleFile() error {
	f, err := os.Open("puzzle_input.txt")
	if err != nil {
		return err
	}
	nums := make(map[int]int)
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()

		num, err := strconv.Atoi(line)
		if err != nil {
			return err
		}
		nums[num] += 1
	}
	if err := scanner.Err(); err != nil {
		return err
	}

	sortedNums := slices.SortedFunc(maps.Keys(nums), func(a, b int) int {
		return cmp.Compare(nums[b], nums[a])
	})

	res := sortedNums[0] * sortedNums[1] * sortedNums[2]
	fmt.Printf("The three most common ids are: 1. %v, 2. %v, 3. %v\n", sortedNums[0], sortedNums[1], sortedNums[2])
	fmt.Println(res)

	return f.Close()
}

func readPuzzleFileLeast() error {
	f, err := os.Open("puzzle_input.txt")
	if err != nil {
		return err
	}
	nums := make(map[int]int)
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()

		num, err := strconv.Atoi(line)
		if err != nil {
			return err
		}
		nums[num] += 1
	}
	if err := scanner.Err(); err != nil {
		return err
	}

	sortedNums := slices.SortedFunc(maps.Keys(nums), func(a, b int) int {
		return cmp.Compare(nums[a], nums[b])
	})

	res := sortedNums[0] * sortedNums[1] * sortedNums[2]
	fmt.Printf("The three least common ids are: 1. %v, 2. %v, 3. %v\n", sortedNums[0], sortedNums[1], sortedNums[2])
	fmt.Println("res:", res)

	return f.Close()
}
