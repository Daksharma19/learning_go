package main

import (
	"fmt"
	"time"
)

func main() {
	i := 5

	switch i {
	case 1:
		fmt.Println("One")
	case 2:
		fmt.Println("Two")
	case 3:
		fmt.Println("Three")
	case 4:
		fmt.Println("Four")
	case 5:
		fmt.Println("Five")
	default:
		fmt.Println("Invalid Number")
	}

	// multiple condition switch
	switch time.Now().Weekday() {
	case time.Saturday, time.Sunday:
		fmt.Println("It's the weekend!")
	default:
		fmt.Println("It's a weekday.")
	}

	// type switch
	whoAmI := func(i interface{}) {
		switch i.(type) {
		case int:
			fmt.Printf("I'm an int and my value is %d\n", i)
		case string:
			fmt.Printf("I'm a string and my value is %s\n", i)
		default:
			fmt.Printf("I don't know what I am!\n")
		}
	}
	whoAmI(42)
	whoAmI("Hello, World!")
	whoAmI(3.14)
}
