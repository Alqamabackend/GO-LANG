package main

import "fmt"

func main () {
	day := 3

	switch day {
	case 1:
		fmt.Println("Monday")
	case 2:
		fmt.Println("Tuesday")	
	case 3:
		fmt.Println("Wednesday")
	default:
		fmt.Println("Another day")
	}

	temperature := 10
	switch {
	case temperature < 0 :
		fmt.Println("Freezing weather")
	case temperature >0 && temperature <=10:
		fmt.Println("Very Cold weather")
	default:
		fmt.Println("Moderate weather")
	}
}