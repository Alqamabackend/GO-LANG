package main

import (
	"fmt"
	"time"
)

func hi() {
	fmt.Println("hi")
	time.Sleep(1000 * time.Millisecond)
}

func hello(){
	time.Sleep(1000 * time.Millisecond)
	fmt.Println("hello")

}
func main () {
	go hi()
	go hello()

}