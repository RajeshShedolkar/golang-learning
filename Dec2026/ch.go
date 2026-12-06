
package main

import "fmt"

func main() {
    ch := make(chan []int)

    // go func() {
    //     ch <- []int{1, 2, 3}
    // }()
	for i := 0; i < 10; i++ {
		go func() {
			ch <- []int{i}
		}()
	}

    for i := 0; i < 10; i++ {
        result := <-ch
        fmt.Println(result)
    }
	// result := <-ch
	// fmt.Println(result)
}
