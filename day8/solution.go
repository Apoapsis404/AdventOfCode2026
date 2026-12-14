package main

import (
	"fmt"
	"time"
)

/*
Puzzle Input
Seed: hgvrmpqj
Password start: 1557
Password length: 16
*/

func main() {
	fmt.Println("Hello, Day8!")
	start := time.Now()
	defer func() {
		fmt.Printf("Program took %s\n", time.Since(start))
	}()
	seed := []rune("hgvrmpqj")
	passStart := 1557
	passLength := 16
	exSeed := extendSeed(seed, 0, passStart, passLength)
	for _, c := range exSeed {
		fmt.Printf("%c", c)
	}
	fmt.Println("\nPassword is:", string(exSeed[passStart-1:passStart-1+passLength]))
}

func extendSeed(seed []rune, step, start, length int) []rune {
	for i := step * 2; i >= step; i-- {
		seed = append(seed, seed[i])
	}
	if len(seed) >= start+length {
		return seed
	}
	return extendSeed(seed, step+1, start, length)
}
