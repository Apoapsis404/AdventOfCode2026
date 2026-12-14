package main

import (
	"container/list"
	"fmt"
	"strconv"
	"strings"
)

// func main() {
// 	fmt.Println("Hello, day7!")
// 	start := time.Now()
// 	defer func() {
// 		fmt.Printf("Program took %s\n", time.Since(start))
// 	}()
// 	puzzle_file := os.Args[1]
// 	inp := readInputFile(puzzle_file)
// 	// countNodes(inp)
// 	nodes, unsolved := parse(inp)
// 	// for inst, uns := range unsolved {
// 	// 	fmt.Println(inst, uns)
// 	// }
// 	solve(&nodes, unsolved)
// 	for n, val := range nodes {
// 		fmt.Println(n, val)
// 	}
// 	fmt.Println("X:", nodes["X"])

// }

// func countNodes(input []string) {
// 	nodes := make(map[string]int, 0)

// 	for _, s := range input {
// 		parts := strings.Split(s, " ")
// 		nodes[parts[0]]++
// 		if parts[2] != "at" {
// 			if parts[2] == "between" {
// 				nodes[parts[3]]++
// 				nodes[parts[5]]++
// 			} else {
// 				nodes[parts[4]]++
// 			}
// 		}
// 	}
// 	for n, i := range nodes {
// 		if i > 1 {
// 			continue
// 		}
// 		fmt.Println(n)
// 	}
// }

type Node struct {
	x int
	y int
}

type InstructionType int

const (
	inline InstructionType = iota
	between
	from
)

// For instruction "from" the deltas will be stored in nB
type Instruction struct {
	instType InstructionType
	nA, nB   string
}

// func eqInstruction(instA, instB Instruction) bool {
// 	if instA.instType != instB.instType {
// 		return false
// 	}
// 	return (instA.nA == instB.nA && instA.nB == instB.nB) || (instA.nA == instB.nB && instA.nB == instB.nA)
// }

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
func inverseDelta(s string) string {
	split := strings.Split(s, ",")
	dx, err := strconv.Atoi(split[0])
	if err != nil {
		panic(err)
	}
	dy, err := strconv.Atoi(split[1])
	if err != nil {
		panic(err)
	}
	return fmt.Sprintf("%v,%v", -dx, -dy)
}

func checkIfSolved(ns []string, nodes *map[string]Node) bool {
	var solved string
	for _, n := range ns {
		if _, exists := (*nodes)[n]; exists {
			solved = n
			// fmt.Printf("%v is solved, so: ", n)
			break
		}
	}
	if solved == "" {
		return false
	}

	for _, n := range ns {
		(*nodes)[n] = (*nodes)[solved]
	}

	return true
}

// func solve(nodes *map[string]Node, unsolved map[Instruction][]string) {
// 	insts := list.New()
// 	fmt.Println("Putting instructions into a list")
// 	for inst := range unsolved {
// 		insts.PushBack(inst)
// 	}

// 	for insts.Front() != nil {
// 		if _, exists := (*nodes)["X"]; exists {
// 			fmt.Println("THE X IS FOUND!")
// 			return
// 		}

// 		cur := insts.Front().Value.(Instruction)
// 		insts.Remove(insts.Front())
// 		fmt.Printf("Current list length: %v, Solving instruction: %v, with nodes: %v\n", insts.Len(), cur, unsolved[cur])

// 		// Checks if any of the nodes in cur has been solved
// 		// And sets them to the same value if they have been
// 		if checkIfSolved(unsolved[cur], nodes) {
// 			// fmt.Printf("Inst: %v for values %v, is already solved\n", cur, unsolved[cur])
// 			continue
// 		}

// 		var pos Node
// 		if cur.instType == between {
// 			// For between to be solveable nA and nB need to exist
// 			n1, exists := (*nodes)[cur.nA]
// 			if !exists {
// 				insts.PushBack(cur)
// 				continue
// 			}
// 			n2, exists := (*nodes)[cur.nB]
// 			if !exists {
// 				insts.PushBack(cur)
// 				continue
// 			}
// 			pos = Node{
// 				(n1.x + n2.x) / 2,
// 				(n1.y + n2.y) / 2,
// 			}
// 		} else if cur.instType == inline {

// 			nA, exists := (*nodes)[cur.nA]
// 			if !exists {
// 				insts.PushBack(cur)
// 				continue
// 			}
// 			nB, exists := (*nodes)[cur.nB]
// 			if !exists {
// 				insts.PushBack(cur)
// 				continue
// 			}
// 			//From this: C is between A and B
// 			//Follows:   A is inline with B and C
// 			//And: 	   	 B is inline with A and C
// 			pos = Node{
// 				2*nA.x - nB.x,
// 				2*nB.y - nB.y,
// 			}
// 		} else if cur.instType == from {
// 			fromN, exists := (*nodes)[cur.nA]
// 			if !exists {
// 				insts.PushBack(cur)
// 				continue
// 			}
// 			deltas := strings.Split(cur.nB, ",")

// 			pos = shiftNode(fromN, deltas[0], deltas[1])
// 		} else {
// 			panic(fmt.Sprintf("Invalid instruction type: %v", cur.instType))
// 		}

// 		for _, n := range unsolved[cur] {
// 			(*nodes)[n] = pos
// 		}
// 	}
// }

func getNode(node string, nodes *map[string]Node, unsolved *map[string][][]string) Node {
	if _, exists := (*nodes)[node]; exists {
		return (*nodes)[node]
	}
	if _, exists := (*unsolved)[node]; !exists {
		return Node{}
	}

	uns := (*unsolved)[node][0]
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

	list.New()
	return n
}

// func parse(input []string) (map[string]Node, map[Instruction][]string) {
// 	nodes := make(map[string]Node)
// 	// Goes through and parses all nodes that have known location
// 	unsolved := make(map[Instruction][]string)
// 	for _, s := range input {
// 		parts := strings.Split(s, " ")
// 		if parts[2] != "at" {
// 			if parts[2] == "between" {
// 				//Eks: D is between E and B
// 				inst := Instruction{
// 					instType: between,
// 					nA:       parts[3],
// 					nB:       parts[5],
// 				}
// 				unsolved[inst] = append(unsolved[inst], parts[0])

// 				//From this: C is between A and B
// 				//Follows:   A is inline with C and B
// 				//And: 	   	 B is inline with C and A
// 				instInline := Instruction{
// 					instType: inline,
// 					nA:       parts[0],
// 					nB:       parts[5],
// 				}
// 				unsolved[instInline] = append(unsolved[instInline], parts[3])

// 				instInline2 := Instruction{
// 					instType: inline,
// 					nA:       parts[0],
// 					nB:       parts[3],
// 				}
// 				unsolved[instInline2] = append(unsolved[instInline2], parts[5])

// 			} else if parts[3] == "from" {

// 				//Eks: C is -91,+60 from D
// 				inst := Instruction{
// 					instType: from,
// 					nA:       parts[4],
// 					nB:       parts[2],
// 				}
// 				unsolved[inst] = append(unsolved[inst], parts[0])

// 				// From this: C is -91,+60 from D
// 				// Follows:   D is +91,-60 from C
// 				inv := inverseDelta(parts[2])

// 				inst = Instruction{
// 					instType: from,
// 					nA:       parts[0],
// 					nB:       inv,
// 				}
// 				unsolved[inst] = append(unsolved[inst], parts[4])

// 			} else {
// 				panic(fmt.Sprintf("Unknown instruction: %v", parts))
// 			}
// 			continue
// 		}
// 		coords := strings.Split(parts[3], ",")
// 		x, err := strconv.Atoi(coords[0])
// 		if err != nil {
// 			panic(err)
// 		}
// 		y, err := strconv.Atoi(coords[1])
// 		if err != nil {
// 			panic(err)
// 		}
// 		nodes[parts[0]] = Node{x, y}
// 	}

// 	return nodes, unsolved
// }
