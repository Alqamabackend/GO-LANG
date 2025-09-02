package main

import (
	"fmt"
	"time"
)

func main() {
	currentTime := time.Now()
	fmt.Println("Current Time:", currentTime)

	formatted := currentTime.Format("02/01/2006 , Monday")
	fmt.Println("Formatted Time:", formatted)

	

}