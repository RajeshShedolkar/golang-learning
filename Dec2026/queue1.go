package main

import (
	"fmt"
	"container/list"
	rand "math/rand/v2"
	"time"
)

func main(){
	// queue := list.New()

    // queue.PushBack(10)
    // queue.PushBack(20)
    // queue.PushBack(30)
    // queue.PushBack(40)

    // Traverse
	// for queue.Len() > 0{
	// 	for element := queue.Front(); element != nil; element = element.Next() {
	// 		fmt.Print(element.Value, " ")
	// 	}
	// DeQueue(queue)
	// fmt.Println("\nCurrent Iteration completed")
	// }
	Avg(100)
}

func PrintQueue(queue *list.List){
	for element := queue.Front(); element != nil; element = element.Next() {
		fmt.Print(element.Value, " ")
	}
	fmt.Println("")
}

func EnQueue(q *list.List, value int){
	q.PushBack(value)
}
func DeQueue(q *list.List)(int, bool){
	element := q.Front()

	if element==nil{
		return 0, false
	}
	q.Remove(element)
	return element.Value.(int), true
}

func RandomNumber()int{
	rand_time_int :=  time.Duration(rand.IntN(1000)) 
	time.Sleep(rand_time_int * time.Millisecond)
	num := rand.IntN(100000)
	return num
}

func Avg(N int){
	queue := list.New()
	curr_sum := 0
	var stream_num int
	for true{
		stream_num = RandomNumber()
		if queue.Len() < N{
			EnQueue(queue, stream_num)
			curr_sum+=stream_num
		}else{
			front_num, _ := DeQueue(queue)
			EnQueue(queue, stream_num)
			// PrintQueue(queue)
			curr_sum = curr_sum-front_num+stream_num
			avg := curr_sum/N
			fmt.Println("Current Avg: ", avg, "curr_sum: ", curr_sum, "N: ", N)
		}
	}
}