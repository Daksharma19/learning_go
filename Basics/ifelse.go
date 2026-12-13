package main

import "fmt"
// go does not have ternary operator
func main(){
	var age int 
	fmt.Println("Enter Age : ")
	fmt.Scan(&age)
	if age >= 18 {
		fmt.Println("You are an adult")
	} else if age >= 13 {
		fmt.Println("You are a minor")
	} else {
		fmt.Println("You are a child")
	}

	role := "admin"
	hasPermissions := true
	if role == "admin" && hasPermissions {
		fmt.Println("You have access to the admin panel")
	} else {
		fmt.Println("You do not have access to the admin panel")
	}

	
}
