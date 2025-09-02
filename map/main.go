package main

import "fmt"

func main () {
	students := make(map[string]int)
	students["Alice"] = 85
	students["Bob"] = 90
	students["Charlie"] = 78

	// fmt.Println("marks of bob is " , students["Bob"])

	delete (students , "Bob")

	// fmt.Println("marks of bob is " , students["Bob"])

	person := map[string]int {

		"David": 92,
		"Eve": 88,
	}

	for index , value := range person {
		fmt.Printf("key is %s and value is %d \n" ,index , value ) 
	}

}