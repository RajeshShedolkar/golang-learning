package main

import (
	"fmt"
	"container/list"
)

func main(){
	queue := list.New()

    queue.PushBack(10)
    queue.PushBack(20)
    queue.PushBack(30)
    queue.PushBack(40)

    // Traverse
    for element := queue.Front(); element != nil; element = element.Next() {
        fmt.Println(element.Value)
    }
}