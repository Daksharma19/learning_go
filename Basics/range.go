package main

import "fmt"

func main() {
	var n int
	fmt.Println("Enter array size: ")
	fmt.Scan(&n)

	var arr = make([]int,n)
	fmt.Println("Enter values: ")
	for i := 0; i < n; i++ {
		fmt.Scan(&arr[i])
	}
	sum := 0
	for _, value := range arr{ 
		// fmt.Println(i)
		sum += value
	}
	fmt.Println("Sum: ", sum)

	// unicode code point rune
	// i is starting byte of rune
	for i , c := range "hello" {
		fmt.Println(i,string(c))
	}
}