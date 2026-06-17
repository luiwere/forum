package handlers

import (
	"html/template"
	"fmt"
	"net/http"
)

func PostHandler(w http.ResponseWriter, r *http.Request) {
	tmplt, err := template.ParseFiles("templates/post.go")
	if err != nil {
		fmt.Println("Return")
		return
	}

	tmplt.Execute(w, nil)
}