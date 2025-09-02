package main

import (
	"encoding/json"
	"fmt"
)

type Person struct {
	Name string `json:"name"`
	Age  int	`json:"age"`
	IsAdult bool `json::isAdult"`
}

func main () {
	person := Person{Name  :"Alqama" , Age : 30 , IsAdult : true}
	jsonData , err:= json.Marshal(person)
	if err != nil {
		fmt.Println("Error : ",err )
		return
	}
	fmt.Println("json data is " , string(jsonData))

	// decoding (unmarshalling)
	 var person2 Person 
	 err=json.Unmarshal(jsonData , &person2)
	 if err != nil {
		fmt.Println("error is " , err)
		return
	 }
	 fmt.Println("person2 is after unmarshal" , person2)
}
