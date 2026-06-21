package handlers

import (
	"database/sql"
	"forum/database"
	"net/http"
	"strconv"
	"strings"
)

func CreateCommentHandler(w http.ResponseWriter, r *http.Request) {
	postIDstring := r.URL.Query().Get("id")
	if postIDstring == "" {
		http.Error(w, "Missing post ID in link reference", http.StatusBadRequest)
	}

	postID, err := strconv.Atoi(postIDstring)
	if err != nil {
		http.Error(w, "Unable to convert string to int", http.StatusBadRequest)
		return
	}

	cookie, err := r.Cookie("session_token")
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	userID, err := database.GetUserIDByToken(cookie.Value)
	if err == sql.ErrNoRows {
		// Token was kicked out or expired
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	} else if err != nil {
		http.Error(w, "Server session verification error", http.StatusInternalServerError)
		return
	}
	content := strings.TrimSpace(r.FormValue("content"))
	if content == "" {
		http.Error(w, "Comment content cannot be empty", http.StatusBadRequest)
		return
	}

	err = database.CreateComment(userID, postID, content)
	if err != nil {
		http.Error(w, "Database error saving comment", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/post?id="+postIDstring, http.StatusSeeOther)

}
