package main

import (
	"bufio"
	"fmt"
	"io"
	"iter"
	"log"
	"os"
	"strconv"
)

type Heap[T any] struct {
	data []T // data[0] unused; root at data[1]
	less func(a, b T) bool
}

func NewHeap[T any](less func(a, b T) bool) *Heap[T] {
	return &Heap[T]{data: make([]T, 1), less: less}
}

func (h *Heap[T]) Len() int {
	return len(h.data) - 1
}

func (h *Heap[T]) Push(x T) {
	h.data = append(h.data, x)
	h.up(len(h.data) - 1)
}

func (h *Heap[T]) Pop() T {
	n := len(h.data) - 1
	h.data[1], h.data[n] = h.data[n], h.data[1]
	x := h.data[n]
	h.data = h.data[:n]
	h.down(1)
	return x
}

func (h *Heap[T]) Iter() iter.Seq[T] {
	return func(yield func(T) bool) {
		for _, k := range h.data[1:] {
			if !yield(k) {
				return
			}
		}
	}
}

func (h *Heap[T]) up(i int) {
	for i > 1 {
		parent := i / 2
		if !h.less(h.data[i], h.data[parent]) {
			break
		}
		h.data[i], h.data[parent] = h.data[parent], h.data[i]
		i = parent
	}
}

func (h *Heap[T]) down(i int) {
	n := len(h.data) - 1
	for {
		left := 2 * i
		if left > n {
			break
		}
		smallest := left
		if right := left + 1; right <= n && h.less(h.data[right], h.data[left]) {
			smallest = right
		}
		if !h.less(h.data[smallest], h.data[i]) {
			break
		}
		h.data[i], h.data[smallest] = h.data[smallest], h.data[i]
		i = smallest
	}
}

func solve1(nums []int) int {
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
	heap := NewHeap(func(a, b heapItem) bool { return a.cnt <= b.cnt })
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

func solve2(nums []int) int {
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
	heap := NewHeap(func(a, b heapItem) bool { return a.cnt >= b.cnt })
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

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatalf("error opening file: %s", err)
	}
	nums, err := parse(file)
	if err != nil {
		log.Fatalf("error parsing file: %s", err)
	}
	fmt.Printf("Part 1: %d\n", solve1(nums))
	fmt.Printf("Part 2: %d\n", solve2(nums))
}
