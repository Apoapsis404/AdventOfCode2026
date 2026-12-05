package main

import (
	"fmt"
	"log"
	"strconv"
	"time"
)

func main() {
	fmt.Println("Hello, Day5")

	start := time.Now()
	defer func() {
		fmt.Printf("Program took %s\n", time.Since(start))
	}()

	set := make(map[string]struct{})

	puzzleInput := []string{"[0->3]", "[/2]", "[9]", "[bksp]", "[oct]", "[*5]", "[1->9]", "[4]", "[*7]"}
	// exInput := []string{"[9]", "[*9]", "[/2]", "[1->9]", "[oct]", "[bksp]"}

	combs := generateCombinations(puzzleInput, 3)
	for _, comb := range combs {
		res := executeCmds(comb)
		// if _, exists := set[res]; !exists {
		// 	fmt.Printf("%v: %s\n", comb, res)
		// }
		set[res] = struct{}{}
	}

	res := 0
	for k := range set {
		intVal, err := strconv.Atoi(k)
		if err != nil {
			log.Fatal(err)
		}
		res += intVal
	}

	fmt.Println(res)

}

func executeCmds(input []string) string {
	value := "0"
	for _, inp := range input {
		parseInput(&value, inp)
	}
	return value
}
func parseInputEx(value *string, input string) {
	switch input {
	case "[/2]":
		divideBy(value, 2)
	case "[9]":
		addDigit(value, '9')
	case "[bksp]":
		bksp(value)
	case "[oct]":
		oct(value)
	case "[*9]":
		multiplyBy(value, 9)
	case "[1->9]":
		replaceBy(value, '1', '9')
	default:
		panic(fmt.Sprintf("Unknown command: %s", input))
	}
}

func parseInput(value *string, input string) {
	switch input {
	case "[0->3]":
		replaceBy(value, '0', '3')
	case "[/2]":
		divideBy(value, 2)
	case "[9]":
		addDigit(value, '9')
	case "[bksp]":
		bksp(value)
	case "[oct]":
		oct(value)
	case "[*5]":
		multiplyBy(value, 5)
	case "[1->9]":
		replaceBy(value, '1', '9')
	case "[4]":
		addDigit(value, '4')
	case "[*7]":
		multiplyBy(value, 7)
	default:
		panic(fmt.Sprintf("Unknown command: %s", input))
	}
}

func oct(value *string) {
	intVal, _ := strconv.Atoi(*value)
	*value = strconv.FormatInt(int64(intVal), 8)
}

func replaceBy(value *string, from, to rune) {
	runes := []rune(*value)
	for i, c := range runes {
		if c == from {
			runes[i] = to
		}
	}
	*value = string(runes)
}

func bksp(value *string) {
	if len(*value) == 1 {
		*value = "0"
		return
	}
	*value = (*value)[:len(*value)-1]
}

func divideBy(value *string, digit int) {
	intVal, _ := strconv.Atoi(*value)
	intVal /= digit
	*value = strconv.Itoa(intVal)
}

func multiplyBy(value *string, digit int) {
	intVal, _ := strconv.Atoi(*value)
	intVal *= digit
	*value = strconv.Itoa(intVal)
}

func addDigit(value *string, digit rune) {
	if *value == "0" {
		*value = string(digit)
		return
	}
	*value += string(digit)
}

func generateCombinations(chars []string, k int) [][]string {
	var results [][]string
	var current []string

	var backtrack func()
	backtrack = func() {
		// Stop recursing once we reach the maximum length k
		if len(current) == k {
			return
		}

		for _, ch := range chars {
			// 1. Choose: append the character
			current = append(current, ch)

			// 2. Record: make a copy so future mutations don't overwrite it
			comb := make([]string, len(current))
			copy(comb, current)
			results = append(results, comb)

			// 3. Explore: go one level deeper
			backtrack()

			// 4. Unchoose (Backtrack): remove the last character
			current = current[:len(current)-1]
		}
	}

	backtrack()
	return results
}

// func permutationsUpToK[T any](arr []T, k int) [][]T {
// 	var result [][]T
// 	var current []T
// 	used := make([]bool, len(arr))

// 	var backtrack func()
// 	backtrack = func() {
// 		// Record every non-empty permutation up to length k
// 		if len(current) > 0 {
// 			perm := make([]T, len(current))
// 			copy(perm, current)
// 			result = append(result, perm)
// 		}

// 		// Stop branching once we hit max length k
// 		if len(current) == k {
// 			return
// 		}

// 		for i := 0; i < len(arr); i++ {
// 			if used[i] {
// 				continue
// 			}
// 			used[i] = true
// 			current = append(current, arr[i])

// 			backtrack()

// 			// Backtrack
// 			current = current[:len(current)-1]
// 			used[i] = false
// 		}
// 	}

// 	backtrack()
// 	return result
// }
