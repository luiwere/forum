package main

import (
	"fmt"
	"html/template"
	"net/http"

	"forum/database"
	"forum/handlers"
)

type HomePageData struct {
	CurrentUser interface{}
	ActiveTab string
	ActiveCategory string
	Categories interface{}
	Posts interface{}
}

func NoCacheMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, private")
		w.Header().Set("Pragma", "no-cache")
		w.Header().Set("Expires", "0")
		next(w, r)
	}
}

func HomeHandler(w http.ResponseWriter, r *http.Request) {

	currentUser, _ := database.GetCurrentUser(r)

	data := HomePageData{
		CurrentUser: currentUser,
		ActiveTab: "home",
	}

	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		fmt.Printf("ACTUAL SYSTEM ERROR: %v\n", err)
		http.Error(w, "HTML file not found on the server", http.StatusInternalServerError)
		return
	}

	tmpl.Execute(w, data)
}

func main() {

	database.Database()

	if database.DB != nil {
		defer database.DB.Close()
	}

	fmt.Println("Server is active, visit: http://localhost:8080")

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	http.HandleFunc("/", NoCacheMiddleware(HomeHandler))

	http.HandleFunc("/register", handlers.RegisterHandler)

	http.HandleFunc("/createpost", (NoCacheMiddleware(handlers.PostHandler))

	http.HandleFunc("/login", handlers.LoginHandler)

	http.HandleFunc("/logout", handlers.LogoutHandler)

	http.ListenAndServe(":8080", nil)
}
