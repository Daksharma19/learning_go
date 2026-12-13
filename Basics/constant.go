package main
import "fmt"

const e = 2.71828
func main() {
	const pi float64 = 3.14
	const name = 
	"Daksh"

	// constant grouping
	const (
		port = 5000
		host = "localhost"
	)
	fmt.Println("Pi: ", pi)
	fmt.Println("E: ", e)
	fmt.Println("Name: ", name)
	fmt.Println("Port: ", port)
	fmt.Println("Host: ", host)
}