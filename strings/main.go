package main

import (
	"fmt"
	"strings"
)

func main () {
	data := "apple.banana.cheery"
	k := strings.Split(data, ".")
	fmt.Println("data is " , k)

	str := "one two two three"
	c := strings.Count(str, "two")
	fmt.Println("data counnt is " , c)

}