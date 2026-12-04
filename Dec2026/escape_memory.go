package main

import "fmt"

func getValue() *int {
    x := 100
    return &x
}

func d() {
    x := 10

    defer fmt.Println("Value:", x)

    x = 50

    defer fmt.Println("Final:", x)

    fmt.Println("Main:", x)
}


func main() {
    p := getValue()
	d()
    fmt.Println(*p)
}