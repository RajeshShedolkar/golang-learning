package main

func main(){
	
}

type MaxHeap struct {
	data [] int
}

func (h *MaxHeap) Insert(value int){
	if len(h)==0{

	}
}
func NewMaxHeap() *MaxHeap {
    return &MaxHeap{
        data: make([]int, 0),
    }
}