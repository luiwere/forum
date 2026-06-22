package handlers

import (
	"fmt"
	"html/template"
	"net/http"
	"strings"
	"time"

	"forum/database"
)

type PageData struct {
	Categories  map[string]string // ID -> Name
	FormValues  map[string]string // field -> value
	FieldErrors map[string]string // field -> error message
	Error       string
}

func PostHandler(w http.ResponseWriter, r *http.Request) {
	cats, err := database.GetCategoriesForForm()
	if err != nil {
		http.Error(w, "Failed to load categories", http.StatusInternalServerError)
		return
	}

	data := PageData{
		Categories:  cats,
		FormValues:  make(map[string]string),
		FieldErrors: make(map[string]string),
	}

	if r.Method == http.MethodGet {
		renderTemplate(w, data)
		return
	}

	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}

		title := strings.TrimSpace(r.FormValue("title"))
		category := strings.TrimSpace(r.FormValue("category"))
		content := strings.TrimSpace(r.FormValue("content"))

		data.FormValues["title"] = title
		data.FormValues["category"] = category
		data.FormValues["content"] = content

		if len(title) < 5 {
			data.FieldErrors["title"] = "Title too short."
		}
		if category == "" {
			data.FieldErrors["category"] = "Pick a category."
		}
		if content == "" {
			data.FieldErrors["content"] = "Content cannot be empty."
		}

		if len(data.FieldErrors) > 0 {
			data.Error = "Fix errors below."
			w.WriteHeader(http.StatusUnprocessableEntity)
			renderTemplate(w, data)
			return
		}

		//replaced the previous post to db saving logic.
		currentUser, err := database.GetCurrentUser(r)
		if err != nil || currentUser == nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		postID, err := database.CreatePost(
			currentUser.ID,
			title,
			content,
		)

		if err != nil {
			http.Error(w, "Failed to save post", http.StatusInternalServerError)
			fmt.Println("Error creating post:", err)
			return
		}

		err = database.AddPostCategory(
			postID,
			category,
		)

		if err != nil {
			http.Error(w, "Failed to save category", http.StatusInternalServerError)
			fmt.Println("Error creating post category:", err)
			return
		}

		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
}

func renderTemplate(w http.ResponseWriter, data PageData) {
	funcMap := template.FuncMap{
		"upper": strings.ToUpper,
		"formatTime": func(t time.Time) string {
			return t.Format("Jan 02, 2006")
		},
	}

	tmplt, err := template.New("createpost.html").Funcs(funcMap).ParseFiles("templates/createpost.html")
	if err != nil {
		http.Error(w, "Template error", http.StatusInternalServerError)
		fmt.Println("Error parsing template:", err)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmplt.Execute(w, data); err != nil {
		fmt.Println("Error executing template:", err)
	}
}
