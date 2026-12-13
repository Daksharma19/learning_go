package main

import "fmt"

// default pass is by value 
// func changeNum(num int) {
// 	num--
// 	fmt.Println("Inside Change : ",num)
// }

// by reference
func changeNum(num *int) {
	*num--
	fmt.Println("Inside Change : ",*num)
}
func main() {
	num := 5
	fmt.Println("Before Change : ",num)	
	changeNum(&num)

	fmt.Println("Memory Address: ",&num)
	fmt.Println("After Change : ",num)	
}