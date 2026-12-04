package main
import "fmt"
func createUser() *int {
    x := 100
    return &x
}

func calculate() int {
    a := 10
    b := 20

    return a + b
}

func main() {
    // user := createUser()
	c := calculate()
    // fmt.Println(*user, c)
	fmt.Println(c)
}