package main

import (
	"fmt"
	"net/url"
)

func main() {

	myUrl := "https://jsonplaceholder.typicode.com/todos/1"
	parsedURL , err := url.Parse(myUrl)
	if err != nil {
		fmt.Println("error is ", err)
		return
	}
	fmt.Println("url is " , parsedURL)
	fmt.Println("scheme is ", parsedURL.Scheme)
	fmt.Println("host is ", parsedURL.Host)
	fmt.Println("path is ", parsedURL.Path)
	fmt.Println("rawQuery is ", parsedURL.RawQuery)




	


}
