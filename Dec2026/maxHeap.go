package main

import "fmt"

func main(){
	
}

type MaxHeap struct {
	data []int
	curr_pointer int
	size int

}

func (h *MaxHeap) Insert(value int){
	if len(h)==0{

	}
}
func NewMaxHeap() *MaxHeap {
    return &MaxHeap{
        data: make([]int, 0),
		curr_pointer: -1,
		size: 5,
    }
}

func (h *MaxHeap) InsertHeap(value int){
	if h.curr_pointer < 0{
		h.data = append(h.data, value)
		h.curr_pointer = 0
	} else if h.curr_pointer==h.size{
		fmt.Println("No more insertion allowed")
	} else{
		
	}
}