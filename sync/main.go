package main

import (
	"fmt"
	"sync"
)


func worker (i int , wg *sync.WaitGroup) {
	fmt.Printf("worker started %d \n" , i)

	fmt.Printf("worker ended %d \n" , i)
	defer wg.Done()
}
func main () {
	var wg sync.WaitGroup
	for i:=1 ; i<=3 ; i++ {
		wg.Add(1)
		go worker(i , &wg)
	}
	wg.Wait()
	fmt.Println("all workers done")
}