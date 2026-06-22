package handlers

import (
	"html/template"
	"net/http"

	"forum/database"
)

type LikedPostsPage struct {
	CurrentUser *database.User
	Posts       []database.Post
}

func LikedPostsHandler(w http.ResponseWriter, r *http.Request) {
	currentUser, err := database.GetCurrentUser(r)
	if err != nil || currentUser == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	posts, err := database.GetLikedPostsByUser(currentUser.ID)
	if err != nil {
		http.Error(w, "Failed to load liked posts", http.StatusInternalServerError)
		return
	}

	data := LikedPostsPage{
		CurrentUser: currentUser,
		Posts: posts,
	}

	tmpl, err := template.ParseFiles("templates/likedposts.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	tmpl.Execute(w, data)
}