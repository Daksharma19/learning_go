package main
import "fmt"

func main() {
	var nums[4]bool
	fmt.Println(nums)

	// zeroed values => int - 0 , string - "" , bool - false 

	var name[3]string
	name[0] = "Daksh"
	name[1] = "John"
	name[2] = "Doe"
	
	fmt.Println(name)

	arr := [3]int{3,4,5}
	fmt.Println(arr)

	mat := [2][3]int{{1,2,3},{4,5,6}}
	fmt.Println(mat)
	// fmt.Println(len(nums))
}