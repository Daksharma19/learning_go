package main

import "fmt"

func counter() func() int {
	count := 0
	// took reference of outer scoop variable used inside closure function
	return func() int {
		count++
		return count
	}
}
func main() {
	increment := counter()
	fmt.Println(increment())
	fmt.Println(increment())
	fmt.Println(increment())

}
