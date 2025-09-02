package main

import "fmt"

func main () {
	var name [5]string
	name[0] = "alqama"
	name[1] = "ashad"

	var numbers = [5]int{1,2,3,4,5}

	fmt.Println("length is " , len(numbers))

	fmt.Println("name is " , name)
	fmt.Println("numbers is " , numbers)
}