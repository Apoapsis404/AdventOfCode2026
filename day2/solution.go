package main

import (
	"cmp"
	"fmt"
	"slices"
)

func main() {
	input := `rbvvbgvvvbbgorrbrrgvvbvrbrvbbgobvrbvbboggovvgovorbvvobrrrvgrbbovbvbbvovvgvbbvrgbbobvbrrbogobbobgrbvgbvrrvgvvbvbrovbvboovoovbgbboovoobobobvovogvrobvvvvvvbvrbvbbooroogobrorvobrovovgbvbvbborrrbvrorobvogvvrvbgbbvbrgboobbrgbvbrvbggbogovrvrvrbvbvvvbvogrvbvrvorovbvorobovrvogrvrgbgvvrrbrbvvvbvvovvorrvbvbrvbvogvgvrrggrgrvbgvbbvobrogrbbvrrggobvvvbvvbgbrvgovbbgrbvgrvobvbbbvrgovrvbbvooobrrrrgvvbgooggrvvbvrobvrvbobvbvrorbvoobrbrvvvoooovoggbbborgrgobvgorobvvbvborgvovvrrrgvgvbgobobobvborgrbvovovvvbvgrrbvbggbrvobogovvrvvgvrbvgvobvvbbbrrvrgbvvbovbbgvobvvgbbovrogbogbvgbbbvvvobrbvvbgvvboboggbbrborbbbvbvbobogovvvboovbvbrvovvgbbrroroobobvbgvrgbroogrovbrrrbobvvrobbgogrbrvvbrggvvrogoorvvovbggbovvgvbvrorvbovrvboorbrvbrrborbvovrvbovvvbvbrbrvvgorvbovbvvbgorvvvvbrorvgrovvvrbbbvggobbvobvvbbgbbrbgboogrobrooobbogbgbovovrbvvogrrrvvrbbvvbrovogogobrvgvovbovogbrovbobrobrvvbooovvobbvvgbgboobbrvbbovvbbrvbbbovvbobooovvbobgvvvovvggrvbrbbbvbvbrbogbrgvgovrvbrgvovbrvvvvovovvvvorrbvgogrvbbbrborrvbvvogvv`

	// findDistance("roygbv")
	// findDistance("vbgyor")
	// findDistance("vvvvvv")
	// findDistance(input)
	sortedProgram("rybryb")
	sortedProgram("vrvbvg")
	sortedProgram("groovyyoyo")
	sortedProgram("roygbvroygbvroygbv")
	sortedProgram(input)
}

func customSortString(s string) string {
	order := "rvbgyo"
	rank := make(map[rune]int)
	for i, char := range order {
		rank[char] = i
	}

	res := []rune(s)
	slices.SortFunc(res, func(a, b rune) int {
		return cmp.Compare(rank[a], rank[b])
	})

	return string(res)
}

func sortedProgram(program string) {
	css := customSortString(program)
	fmt.Println(program, css)
	findDistance(css)
}

func findDistance(program string) {

	cur := 'r'
	cur_num := getNum(cur)
	sum := 0

	for _, char := range program {
		next_num := getNum(char)
		if next_num == cur_num {
			sum += 6
		} else {
			// res := mod(next_num-cur_num, 6)
			// fmt.Println(res)
			sum += mod(next_num-cur_num, 6)
		}
		cur_num = next_num
	}

	fmt.Printf("The robots would travel a total distance of %v\n", sum)
}

func mod(a, m int) int {
	return (a%m + m) % m
}

func getNum(cur rune) int {
	switch cur {
	case 'r':
		return 0
	case 'o':
		return 1
	case 'y':
		return 2
	case 'g':
		return 3
	case 'b':
		return 4
	case 'v':
		return 5
	default:
		return 6
	}
}
