package main 

import "fmt"

func divide (a, b float64) (float64 , error) {
	if b == 0 {
		return 0, fmt.Errorf("not allowed")
	}
	return a/b, nil
}

func main () {
	nam, _ := divide (10 ,0)
	fmt.Println(nam)
}