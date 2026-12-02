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
	for _, nextChar := range input {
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
	counts := make(map[byte]int)
	for _, ch := range input {
		if _, ok := counts[ch]; !ok {
			counts[ch] = 0
		}
		counts[ch] += 1
	}

	optimal := make([]byte, len(input))
	p := 0
	for _, ch := range []byte{'r', 'v', 'b', 'y', 'g', 'o'} {
		if count, ok := counts[ch]; ok {
			for range count {
				optimal[p] = ch
				p += 1
			}
		}
	}

	return part1(optimal)
}

func Solve(input []byte) (int, int, error) {
	return part1(input), part2(input), nil
}
