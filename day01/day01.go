package day01

import (
	"bufio"
	"bytes"
	"io"
	"strconv"

	"aoc-2026/ds"
)

func part1(nums []int) int {
	// Count number of occurances by num
	counts := make([]int, 1000)
	for _, num := range nums {
		counts[num] += 1
	}

	// Find 3 largest
	type heapItem struct {
		num int
		cnt int
	}
	heap := ds.NewHeap(func(a, b heapItem) bool { return a.cnt <= b.cnt })
	for num, cnt := range counts {
		heap.Push(heapItem{num: num, cnt: cnt})
		if heap.Len() > 3 {
			heap.Pop()
		}
	}

	// Multiply 3 largest
	ans := 1
	for item := range heap.Iter() {
		ans *= item.num
	}

	return ans
}

func part2(nums []int) int {
	// Count number of occurances by num
	counts := make([]int, 1000)
	for _, num := range nums {
		counts[num] += 1
	}

	// Find 3 smallest
	type heapItem struct {
		num int
		cnt int
	}
	heap := ds.NewHeap(func(a, b heapItem) bool { return a.cnt >= b.cnt })
	for num, cnt := range counts {
		if cnt == 0 {
			continue
		}
		heap.Push(heapItem{num: num, cnt: cnt})
		if heap.Len() > 3 {
			heap.Pop()
		}
	}

	// Multiply 3 smallest
	ans := 1
	for item := range heap.Iter() {
		ans *= item.num
	}

	return ans
}

func parse(in io.Reader) (nums []int, err error) {
	scanner := bufio.NewScanner(in)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			break
		}
		num, err := strconv.Atoi(line)
		if err != nil {
			return nums, err
		}
		nums = append(nums, num)
	}
	err = scanner.Err()
	return
}

func Solve(input []byte) (int, int, error) {
	nums, err := parse(bytes.NewReader(input))
	if err != nil {
		return 0, 0, err
	}
	return part1(nums), part2(nums), nil
}
