package handlers

import (
	"net/http"
	"strconv"

	"forum/database"
)

func LikeHandler(w http.ResponseWriter, r *http.Request) {
	//check http method
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	//Authenticate user from the session cookie
	cookie, err := r.Cookie("session_token")
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	userID, err := database.GetUserIDByToken(cookie.Value)
	if err != nil || userID == 0 {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	//Parse form inputs , from the likes and dislikes buttons
	postIDStr := r.FormValue("post_id")
	reactionType := r.FormValue("type")

	postID, err := strconv.Atoi(postIDStr)
	if err != nil {
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	//Execute the query
	err = database.SaveReaction(userID, postID, "post", reactionType)
	if err != nil {
		http.Error(w, "Database error handling reaction", http.StatusInternalServerError)
		return
	}

	// 4. Redirect the user back to where they came from (the index feed page)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
