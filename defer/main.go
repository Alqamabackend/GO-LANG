package main

import (
	"fmt"
)

func main () {
	fmt.Println("sb kch thk ho jaega")
	defer fmt.Println("yeh sbse last me print hoga")
	fmt.Println("yeh middle m pehle print hoga")

}