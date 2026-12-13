package main 

// slice  -> dynamic array
import "fmt"
func main() {
	// unintialized slice is nil
	// var nums []int

	// method 1 to make slice
	var nums = make([]int,2,5) // length 2 and capacity 5
	// a good practice is to set length as 0

	nums = append(nums, 1)
	nums = append(nums, 2)
	nums = append(nums, 3)
	fmt.Println(nums)
	
	
	// method 2 to make slice 
	arr := []int{}
	fmt.Println(len(arr))
	fmt.Println(arr)

	// copy slices 
	var nums1 = make([]int,0,5)
	nums1 = append(nums1, 2)
	nums1 = append(nums1, 3)

	var nums2 = make([]int,len(nums1))

	copy(nums2,nums1)
	fmt.Println(nums1,nums2)
	

	// slice operator
	var nums3 = []int{1,2,3}

	fmt.Println(nums3[0:2])
	fmt.Println(nums3[1:])

}