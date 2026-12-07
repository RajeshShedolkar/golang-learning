package main

import (
	"fmt"
	"sync"
)

type Order struct {
    ID     int
    Amount float64
}

func orderService(ch chan Order) {
    order := Order{
        ID:     101,
        Amount: 5000,
    }

    ch <- order
    fmt.Println("Order sent")
}

func paymentService(ch chan Order) {
    order := <-ch

    fmt.Println("Processing payment for order:", order.ID)
    fmt.Println("Amount:", order.Amount)
}

func main() {
    ch := make(chan Order)
	waitGroup := sync.WaitGroup{}
	waitGroup.Add(2)
    go orderService(ch)
    go paymentService(ch)
	//waitGroup.Wait()
	fmt.Println("Done", <-ch)
	waitGroup.Done()
	close(ch)
}