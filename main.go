package main

import (
	"fmt"
	"html/template"
	"net/http"
	"forum/database"
)

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	tmplt, err := template.ParseFiles("templates/index.html")
	if err != nil {
		fmt.Printf("ACTUAL SYSTEM ERROR: %v\n", err)
		http.Error(w, "HTML file not found on the server", http.StatusInternalServerError)
		return
	}
	tmplt.Execute(w, nil)
}


func main() {
	//call exported database.
	database.Database()
	//Close database connection when application closes
	if database.Database != nil {
		defer.Database.Close()
	}
	fmt.Println("Server is active")
	http.HandleFunc("/", HomeHandler)
	http.ListenAndServe(":8080", nil)
}