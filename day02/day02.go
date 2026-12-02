package day02

var posLookup = map[byte]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

var wayLookup = []byte{'r', 'o', 'y', 'g', 'b', 'v'}

func part1(input []byte) int {
	pos := 0
	for i, nextChar := range input {
		_ = i
		currOrder := posLookup[wayLookup[pos%6]]
		nextOrder := posLookup[nextChar]
		if nextOrder > currOrder {
			pos += nextOrder - currOrder
		} else if nextOrder < currOrder {
			pos += 6 - currOrder + nextOrder
		} else {
			pos += 6
		}
	}
	return pos
}

func part2(input []byte) int {
	_ = input
	return 0
}

func Solve(input []byte) (int, int, error) {
	return part1(input), part2(input), nil
}
