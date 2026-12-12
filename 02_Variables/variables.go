package main

import "fmt"
// always use var keyword to declare a variable in Go. Or delete the unused variable to avoid compilation error.
func main() {
	// method 1 : var keyword - variable name - data type - value
    var name string = "Daksh"
	var username string 
	username = "daksh123"

	// method 2 : var keyword - variable name - value (data type is inferred)
	var message = "Hello, World!"

	// method 3 : shorthand syntax (only to used inside function)
	answer := 42

    fmt.Println("Name: ",name)
    fmt.Println("Username: ",username)
    fmt.Println(message)
    fmt.Println(answer)

}