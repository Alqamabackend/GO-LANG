package main

import "fmt"

func modify(num *int) {
	*num = *num * 5
}

func main () {
	var num int =2

	// var ptr * int
	// ptr = &num

	 ptr := &num

	fmt.Println("Value of num is", num)
	fmt.Println("Address of num is", ptr)

	value := 5
	modify(&value)
	fmt.Println("Value after modification is", value)
}