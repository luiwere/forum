package main

import (
	"html/template"
	"net/http"
	"fmt"
)

func HomeHandler(w http.ResponseWriter, r*http.Request) {
	template, err := template.ParseFiles("templates/index.html")
	if err != nil {
		fmt.Println("Unable to find the html file at location specified")
	}
	template.Execute(w, nil)
}

func main() {
	fmt.Println("Server is active at 8080")
	http.HandleFunc("/", HomeHandler)
	http.ListenAndServe(":8080", nil)
}
