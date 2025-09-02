package main

import "fmt"

func main () {
	// for i:=1 ;i<=2 ;i++ {
	// 	fmt.Println("Iteration", i)
	// }
	// count :=0
	// for{
	// 	fmt.Println("Count:", count)
	// 	count++
	// 	if count >2 {
	// 		break
	// 	}
	// }

	numbers := []int{1,2,3,4,5}
	for index , values := range numbers {
		fmt.Printf("Index: %d, Value: %d\n", index, values)
	}

}