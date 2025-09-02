package main

import "fmt"

type Person struct {
	firstname string
	lastname string
	age int
}

func main () {
	var Alqama Person
	Alqama.firstname = "abc"
	Alqama.lastname = "xyz"
	Alqama.age = 25

	fmt.Println("person is " , Alqama) 

	person1 := Person {
		firstname: "def",
		lastname : "uvw",
		age : 12,
	}
	fmt.Println("person1 is " , person1)

	var person2 = new(Person)
	person2.firstname = "ghi"
	person2.lastname = "rst"
	person2.age = 30
	fmt.Println("person2 is " , person2)
}