package main

import "fmt"

// for -> only construct in go for looping
func main() {

	// while loop
	fmt.Println("While Loop")
	i := 1
	for i <= 5 {
		fmt.Println(i)
		i += 1
	}

	// infinite loop
	// for {
	// 	fmt.Println("Infinite Loop")
	// }

	fmt.Println("For Loop")
	// for loop
	for j := 1; j <= 5; j++ {
		if j == 3 {
			// fmt.Println("Skipping 3")
			// break
			continue
		}
		fmt.Println(j)
	}

	// Range
	fmt.Println("Range Loop")
	for k := range 3 {
		fmt.Println(k)
	}
}