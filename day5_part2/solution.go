package main

import (
	"container/list"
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

	puzzleInput := []string{"[0->3]", "[/2]", "[9]", "[bksp]", "[oct]", "[*5]", "[1->9]", "[4]", "[*7]"}
	// exInput := []string{"[9]", "[*9]", "[/2]", "[1->9]", "[oct]", "[bksp]"}
	res := bfs(puzzleInput)
	fmt.Println(res)

}

func bfs(input []string) int {
	dp := make(map[string]struct{})
	dp["0"] = struct{}{}
	queue := list.New()
	queue.PushBack("0")
	count := 0
	for queue.Front() != nil {
		front := queue.Front()
		// fmt.Println("Front of queue:", front.Value)
		queue.Remove(front)
		if count%1000000 == 0 {
			fmt.Println(count/1000000, front.Value)
		}
		for _, inp := range input {
			count++
			curVal := front.Value.(string)
			newVal := parseInput(curVal, inp)
			if len(newVal) > 4 {
				continue
			}
			if _, exists := dp[newVal]; exists {
				continue
			}
			// fmt.Printf("Pushing %s on to the queue\n", newVal)
			dp[newVal] = struct{}{}
			queue.PushBack(newVal)
		}
		// if count >= 10 {
		// 	break
		// }
	}
	// fmt.Println(dp)

	res := 0
	for k := range dp {
		intVal, err := strconv.Atoi(k)
		if err != nil {
			log.Fatal(err)
		}
		res += intVal
	}
	return res
}

func parseInputEx(value string, input string) string {
	// fmt.Println(input)
	switch input {
	case "[/2]":
		divideBy(&value, 2)
	case "[9]":
		addDigit(&value, '9')
	case "[bksp]":
		bksp(&value)
	case "[oct]":
		oct(&value)
	case "[*9]":
		multiplyBy(&value, 9)
	case "[1->9]":
		replaceBy(&value, '1', '9')
	default:
		panic(fmt.Sprintf("Unknown command: %s", input))
	}
	return value
}

func parseInput(value string, input string) string {
	switch input {
	case "[0->3]":
		replaceBy(&value, '0', '3')
	case "[/2]":
		divideBy(&value, 2)
	case "[9]":
		addDigit(&value, '9')
	case "[bksp]":
		bksp(&value)
	case "[oct]":
		oct(&value)
	case "[*5]":
		multiplyBy(&value, 5)
	case "[1->9]":
		replaceBy(&value, '1', '9')
	case "[4]":
		addDigit(&value, '4')
	case "[*7]":
		multiplyBy(&value, 7)
	default:
		panic(fmt.Sprintf("Unknown command: %s", input))
	}
	return value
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
