package main 
import "fmt"

func add ( a, b int) (result int) {
	result = a + b
	return
}

func main() {
	sum := add(5,6)
	fmt.Println("sum is", sum)
}