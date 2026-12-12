package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	fmt.Println("Hello, day7!")
	start := time.Now()
	defer func() {
		fmt.Printf("Program took %s\n", time.Since(start))
	}()
	puzzle_file := os.Args[1]
	inp := readInputFile(puzzle_file)
	// for _, i := range inp {
	// 	fmt.Println(i)
	// }

	nodes, unsolved := solve(inp)
	// fmt.Println(nodes)
	// fmt.Println(unsolved)
	// for _, n := range nodes {
	// 	fmt.Println(n)
	// }
	node := getNode("SHOVEL", &nodes, &unsolved)
	fmt.Println("Shovel:", node)
	// for k, n := range unsolved {
	// 	fmt.Printf("%s: %v\n", k, n)
	// }
	checkingNode := "HFTMW"
	fmt.Printf("%s: %v\n", checkingNode, unsolved[checkingNode])
	fmt.Printf("%s: %v\n", checkingNode, nodes[checkingNode])

	checkingNode = "RDJ"
	fmt.Printf("%s: %v\n", checkingNode, unsolved[checkingNode])
	fmt.Printf("%s: %v\n", checkingNode, nodes[checkingNode])

	checkingNode = "FTH"
	fmt.Printf("%s: %v\n", checkingNode, unsolved[checkingNode])
	fmt.Printf("%s: %v\n", checkingNode, nodes[checkingNode])

	checkingNode = "RRP"
	fmt.Printf("%s: %v\n", checkingNode, unsolved[checkingNode])
	fmt.Printf("%s: %v\n", checkingNode, nodes[checkingNode])

	// getNode("RDJ", &nodes, &unsolved)
	// for k, n := range nodes {
	// 	fmt.Printf("%s is at [%05d, %05d]\n", k, n.x, n.y)
	// }
}

type Node struct {
	x int
	y int
}

func shiftNode(n Node, sx, sy string) Node {
	dx, err := strconv.Atoi(sx)
	if err != nil {
		panic(err)
	}
	dy, err := strconv.Atoi(sy)
	if err != nil {
		panic(err)
	}

	return Node{
		x: n.x + dx,
		y: n.y + dy,
	}
}

func getNode(node string, nodes *map[string]Node, unsolved *map[string][]string) Node {
	if _, exists := (*nodes)[node]; exists {
		return (*nodes)[node]
	}

	uns := (*unsolved)[node]
	if uns[1] == "between" {
		n1 := getNode(uns[2], nodes, unsolved)
		n2 := getNode(uns[4], nodes, unsolved)

		n := Node{
			(n1.x + n2.x) / 2,
			(n1.y + n2.y) / 2,
		}

		(*nodes)[node] = n
		delete(*unsolved, node)

		return n
	}

	fromN := getNode(uns[3], nodes, unsolved)
	deltas := strings.Split(uns[1], ",")

	n := shiftNode(fromN, deltas[0], deltas[1])
	(*nodes)[node] = n
	delete(*unsolved, node)

	return n

}

func solve(input []string) (map[string]Node, map[string][]string) {
	nodes := make(map[string]Node)
	// Goes through and parses all nodes that have known location
	unsolved := make(map[string][]string)
	for _, s := range input {
		parts := strings.Split(s, " ")
		if parts[2] != "at" {
			unsolved[parts[0]] = parts[1:]
			continue
		}
		coords := strings.Split(parts[3], ",")
		x, err := strconv.Atoi(coords[0])
		if err != nil {
			panic(err)
		}
		y, err := strconv.Atoi(coords[1])
		if err != nil {
			panic(err)
		}
		nodes[parts[0]] = Node{x, y}
	}

	return nodes, unsolved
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
