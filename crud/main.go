package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"strings"
)

type Todo struct {
	UserId int `json:"userId"`
	Id int `json:"id"`
	Title string `json:"title"`
	Completed bool `json:"completed"`
}

func getRequest() {
	res , err:= http.Get("https://jsonplaceholder.typicode.com/todos/1")
	if err != nil {
		fmt.Println("error is " , err)
		return
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		fmt.Println("status is not ok" , res.StatusCode)
		return
	}

	var todo Todo
	err = json.NewDecoder(res.Body).Decode(&todo)
	if err != nil {
		fmt.Println("error is " , err)
		return
	}
	fmt.Println("todo is " , todo)
}

func post(){
	todo := Todo {
		UserId: 23,
		Title: "alqama",
		Completed: true,
	}

	// convert Todo struct to json 
	jsonData, err := json.Marshal(todo)
	if err != nil {
		fmt.Println("error is " , err)
		return
	}
	// convert json data to string
	jsonString := string(jsonData)

	// convert string data to reader
	jsonReader := strings.NewReader(jsonString)
	fmt.Println("json reader is " , jsonReader)
	myURL := "https://jsonplaceholder.typicode.com/todos"
	
	res , err := http.Post(myURL , "application/json" , jsonReader)
	if err != nil {
		fmt.Println("error is " , err)
		return		
	}
	defer res.Body.Close()

	data , _ := ioutil.ReadAll(res.Body)
	fmt.Println("data is " , string(data))

	
}

func update(){
	todo := Todo{
		UserId: 23789,
		Title: "alqama coder",
		Completed: true,
	}
	jsonData , err := json.Marshal(todo)
	if err != nil {
		fmt.Println("error is " , err)
		return
	}
	jsonString := string(jsonData)
	jsonReader := strings.NewReader(jsonString)
	const myURL = "https://jsonplaceholder.typicode.com/todos/1"

	req , err := http.NewRequest(http.MethodPut , myURL , jsonReader)
	if err != nil {
		fmt.Println("error is " , err)
		return
	}	
	req.Header.Set("Content-Type" , "application/json")
	// send the request
	client := http.Client{}
	res , err := client.Do(req)
	if err != nil {
		fmt.Println("error is " , err)	
		return
	}	
	defer res.Body.Close()
	data , _ := ioutil.ReadAll(res.Body)
	fmt.Println("data is " , string(data))


}

func delete (){
	const url = "https://jsonplaceholder.typicode.com/todos/1"
	req , err := http.NewRequest(http.MethodDelete , url , nil)
	if err != nil {
		fmt.Println("error is " , err)
		return		
	}
	client := http.Client{}
	res , err := client.Do(req)
	if err != nil {
		fmt.Println("error is " , err)
		return		
	}	
	defer res.Body.Close()
	fmt.Println("status code is " , res.StatusCode)
}


func main () {
	// getRequest()
	//post()
	//update()
	delete()
}