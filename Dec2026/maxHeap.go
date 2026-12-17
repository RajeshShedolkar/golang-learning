
package main

import "fmt"

type MaxHeap struct {
    data []int
}

func NewMaxHeap() *MaxHeap {
    return &MaxHeap{
        data: make([]int, 0),
    }
}

func (h *MaxHeap) HeapifyUp(index int) {
    for index > 0 {
        parentIndex := (index - 1) / 2

        // Stop if Max Heap property is satisfied
        if h.data[parentIndex] >= h.data[index] {
            break
        }

        // Swap parent and child
        h.data[parentIndex], h.data[index] =
            h.data[index], h.data[parentIndex]

        index = parentIndex
    }
}

func (h *MaxHeap) InsertHeap(value int) {
    h.data = append(h.data, value)

    index := len(h.data) - 1
    h.HeapifyUp(index)

    fmt.Println("Heap:", h.data)
}

func main() {
    h := NewMaxHeap()

    arr := [8]int{12, 23, 3, 12, 34, 1, 2, 13}

    for i := 0; i < len(arr); i++ {
        h.InsertHeap(arr[i])
    }

    fmt.Println("Final Max Heap:", h.data)
}
