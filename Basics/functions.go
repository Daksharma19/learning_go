package main

import "fmt"
func add(a int , b int ) int {
	return a + b
}
func multiply(a, b int ) int {
	return a * b
}
func getLanguages() (string,string,bool){
	return "Go", "Python", true
}
func processIt() func(a int ) int  {
	return func(a int) int{	
		return a * a
	}

}
func main() {
	
	fmt.Println("Add: ", add(5,3))
	fmt.Println("Multiply: ", multiply(5,3))
	language1, language2, value := getLanguages()
	fmt.Println("Languages: ", language1, language2, value)

	// fn := func(a int) int{
	// 	return 2
	// }
	fn := processIt()
	
	fmt.Println(fn(6))
}