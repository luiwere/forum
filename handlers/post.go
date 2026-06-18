package handlers

import (
	"html/template"
	"net/http"
	"strings"
	"time"
)

var tmplt *template.Template //Global variable in oirder to give post to html page

type PageData struct {
	Categories  map[string]string // ID -> Name
	FormValues  map[string]string // field -> value
	FieldErrors map[string]string // field -> error message
	Error       string
}

func PostHandler(w http.ResponseWriter, r *http.Request) {
	data := PageData{
		Categories:  map[string]string{"1": "Tech", "2": "General Discussion", "3": "Sports"},
		FormValues:  make(map[string]string),
		FieldErrors: make(map[string]string),
	}

	if r.Method == http.MethodGet {  //Method get to display get request to post
		tmplt.Execute(w, "templates/createpost.html")
		return
	}

	if r.Method == http.MethodPost {
		data.FormValues["title"] = r.FormValue("title")
		data.FormValues["category_id"] = r.FormValue("category_id")
		data.FormValues["content"] = r.FormValue("content")

		// Validate the form data
		if len(data.FormValues["title"]) < 5 {
			data.FieldErrors["Title"] = "Title too short."
		}
		if data.FormValues["category_id"] == "" {
			data.FieldErrors["Category"] = "Pick a category."
		}

		if len(data.FieldErrors) > 0 {
			data.Error = "Fix errors below."
			renderTemplate(w, data)
			return
		}

		//Save to DB
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	renderTemplate(w, data)
}

func renderTemplate(w http.ResponseWriter, data PageData) {
	funcMap := template.FuncMap{
		"upper":      strings.ToUpper,
		"formatTime": func(t time.Time) string { return t.Format("Jan 02, 2006") },
	}

	tmplt := template.Must(template.New("createpost.html").Funcs(funcMap).ParseFiles("templates/createpost.html"))
	tmplt.Execute(w, data)
}
