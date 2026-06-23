package handlers

import (
	"html/template"
	"net/http"
	"strings"

	"forum/database"
)

type CategoriesPageData struct {
	Categories map[string]string
}

func CategoriesHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method == http.MethodPost {

		name := strings.TrimSpace(
			r.FormValue("name"),
		)

		if name != "" {
			_ = database.CreateCategory(name)
		}

		http.Redirect(
			w,
			r,
			"/categories",
			http.StatusSeeOther,
		)

		return
	}

	categories, err :=
		database.GetCategoriesForForm()

	if err != nil {
		http.Error(w, "Failed to load categories", 500)
		return
	}

	tmpl, err := template.ParseFiles(
		"templates/categories.html",
	)

	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	tmpl.Execute(w, CategoriesPageData{
		Categories: categories,
	})
}