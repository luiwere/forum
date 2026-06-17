package main

import (
	"fmt"
	"html/template"
	"net/http"

	"forum/database"
	"forum/handlers"
)

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		fmt.Printf("ACTUAL SYSTEM ERROR: %v\n", err)
		http.Error(w, "HTML file not found on the server", http.StatusInternalServerError)
		return
	}

	tmpl.Execute(w, nil)
}

func main() {

	database.Database()

	if database.DB != nil {
		defer database.DB.Close()
	}

	fmt.Println("Server is active")

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	http.HandleFunc("/", HomeHandler)

	http.HandleFunc("/register", handlers.RegisterHandler)

	http.HandleFunc("/createpost", handlers.PostHandler)

	http.HandleFunc("/login", handlers.LoginHandler)

	http.ListenAndServe(":8080", nil)
}
