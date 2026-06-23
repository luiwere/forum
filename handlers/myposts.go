package handlers

import (
	"html/template"
	"net/http"

	"forum/database"
)

type MyPostsPage struct {
	CurrentUser *database.User
	Posts       []database.Post
}

func MyPostsHandler(w http.ResponseWriter, r *http.Request) {
	currentUser, err := database.GetCurrentUser(r)
	if err != nil || currentUser == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	posts, err := database.GetPostsByUser(currentUser.ID)
	if err != nil {
		http.Error(w, "Failed to load posts", http.StatusInternalServerError)
		return
	}

	data := MyPostsPage{
		CurrentUser: currentUser,
		Posts: posts,
	}

	tmpl, err := template.ParseFiles("templates/myposts.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	tmpl.Execute(w, data)
}