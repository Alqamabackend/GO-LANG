package main

import (
	"fmt"
	"strconv"
)

func main () {
	var data int = 4

	fmt.Printf("data type is %T\n", data)

	var k float64 = float64(data)
	fmt.Printf("data type is %T\n", k)

	//number to string
	num := 123
	str := strconv.Itoa(num)
	fmt.Printf("data type is %T and value is %v\n", str, str)

	//string to number
	str2 := "256"
	num2, _:= strconv.Atoi(str2)
	fmt.Printf("data type is %T and value is %d\n" , num2 , num2)
}