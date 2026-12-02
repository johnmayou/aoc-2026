package ds

import "iter"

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
