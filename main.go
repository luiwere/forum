package main

import (
	"fmt"
	"html/template"
	"net/http"
)

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	// Using the absolute path to eliminate any folder path ambiguity
	tmplt, err := template.ParseFiles("templates/index.html")
	if err != nil {
		// This will print the exact underlying OS error (e.g., permission denied, no such file)
		fmt.Printf("ACTUAL SYSTEM ERROR: %v\n", err)
		http.Error(w, "HTML file not found on the server", http.StatusInternalServerError)
		return
	}
	tmplt.Execute(w, nil)
}

func main() {
	fmt.Println("Server is active at 8080")
	http.HandleFunc("/", HomeHandler)
	http.ListenAndServe(":8080", nil)
}
