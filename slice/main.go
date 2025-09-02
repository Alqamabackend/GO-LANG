package main

import "fmt"


func main() {
	// numbers := []int{1,2,3,4,5}



	numbers := make([]int , 3 ,5)
	numbers = append (numbers , 5 ,6)
	numbers = append (numbers , 5 ,6)
	fmt.Println("numbers is ", numbers)
	fmt.Println("length is ", len(numbers))
	fmt.Println("capacity is ", cap(numbers))
	
}