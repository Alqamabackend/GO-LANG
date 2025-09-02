package main

import (
	"fmt"
	"io"
	"os"
)

func main () {
	// file , err := os.Create("example.txt")
	// if err != nil {
	// 	fmt.Println("Error creating file:", err)
	// 	return
	// }

	// content := "this is good "
	// byte, err := io.WriteString(file , content)
	// fmt.Println("number of bytes written :" , byte)
	// if err != nil {
	// 	fmt.Println("Error writing to file:", err)
	// 	return 
	// }
	// fmt.Println ("created")

	file , err := os.Open("example.txt")
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	buffer := make([]byte, 1024)
	for {
		n, err := file.Read(buffer)
		if err == io.EOF  {
			break
		}
		if err != nil {
			fmt.Println("Error reading file:", err)
			return
		}
		fmt.Println(string(buffer[:n]))
	}

}