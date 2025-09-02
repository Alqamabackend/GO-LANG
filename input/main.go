package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	fmt.Println("enter your name : ")
	var name string
	// fmt.Scan(&name)
	// fmt.Println("heeloo sir" , name)

	reader := bufio.NewReader(os.Stdin)
	name, _ = reader.ReadString('\n')
	fmt.Println("hello sir", name)
}
