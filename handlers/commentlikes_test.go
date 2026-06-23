package handlers_test

import (
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"forum/database"
	"forum/handlers"

	_ "github.com/mattn/go-sqlite3"
)

func setupTestDBForCommentLikes(t *testing.T) func() {
	t.Helper()
	oldWd, _ := os.Getwd()
	projRoot := filepath.Join(oldWd, "..")
	_ = os.Chdir(projRoot)

	tmp, err := os.CreateTemp("", "forum_test_clikes_*.db")
	if err != nil {
		t.Fatalf("failed to create temp db: %v", err)
	}
	_ = tmp.Close()

	db, err := sql.Open("sqlite3", tmp.Name()+"?_foreign_keys=on")
	if err != nil {
		t.Fatalf("failed to open sqlite db: %v", err)
	}

	database.DB = db

	schemaPath := "database/schema.sql"
	schema, err := os.ReadFile(schemaPath)
	if err != nil {
		t.Fatalf("failed to read schema.sql: %v", err)
	}

	if _, err := database.DB.Exec(string(schema)); err != nil {
		t.Fatalf("failed to exec schema: %v", err)
	}

	return func() {
		database.DB.Close()
		os.Remove(tmp.Name())
		_ = os.Chdir(oldWd)
	}
}

func TestLikeCommentHandler_MethodNotAllowed(t *testing.T) {
	teardown := setupTestDBForCommentLikes(t)
	defer teardown()

	req := httptest.NewRequest(http.MethodGet, "/like-comment", nil)
	rr := httptest.NewRecorder()

	handlers.LikeCommentHandler(rr, req)

	if rr.Result().StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 Method Not Allowed, got %d", rr.Result().StatusCode)
	}
}

func TestLikeCommentHandler_Unauthenticated(t *testing.T) {
	teardown := setupTestDBForCommentLikes(t)
	defer teardown()

	form := url.Values{}
	form.Set("comment_id", "1")
	form.Set("type", "like")

	req := httptest.NewRequest(http.MethodPost, "/like-comment", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	rr := httptest.NewRecorder()
	handlers.LikeCommentHandler(rr, req)

	if rr.Result().StatusCode != http.StatusSeeOther {
		t.Fatalf("expected redirect to login for unauthenticated, got %d", rr.Result().StatusCode)
	}
}

func TestLikeCommentHandler_InvalidCommentID(t *testing.T) {
	teardown := setupTestDBForCommentLikes(t)
	defer teardown()

	form := url.Values{}
	form.Set("comment_id", "abc")
	form.Set("type", "like")

	req := httptest.NewRequest(http.MethodPost, "/like-comment", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	rr := httptest.NewRecorder()

	token := "tok"
	req.AddCookie(&http.Cookie{Name: "session_token", Value: token, Path: "/"})

	_ = database.CreateUser("CLUser", "cluser", "cluser@example.test", "pw")
	var uid int
	database.DB.QueryRow("SELECT id FROM users WHERE email = ?", "cluser@example.test").Scan(&uid)
	database.DB.Exec("INSERT INTO sessions (token, user_id, expired_at) VALUES (?, ?, ?)", token, uid, time.Now().Add(24*time.Hour).Format(time.RFC3339))

	handlers.LikeCommentHandler(rr, req)

	if rr.Result().StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid comment id, got %d", rr.Result().StatusCode)
	}
}

func TestLikeCommentHandler_Success(t *testing.T) {
	teardown := setupTestDBForCommentLikes(t)
	defer teardown()

	_ = database.CreateUser("Author", "author", "cauthor@example.test", "p1")
	_ = database.CreateUser("Liker", "liker", "cliker@example.test", "p2")

	var authorID, likerID int
	database.DB.QueryRow("SELECT id FROM users WHERE email = ?", "cauthor@example.test").Scan(&authorID)
	database.DB.QueryRow("SELECT id FROM users WHERE email = ?", "cliker@example.test").Scan(&likerID)

	postID, err := database.CreatePost(authorID, "Post for comment", "body")
	if err != nil {
		t.Fatalf("CreatePost failed: %v", err)
	}

	if err := database.CreateComment(likerID, int(postID), "a comment"); err != nil {
		t.Fatalf("CreateComment failed: %v", err)
	}

	var commentID int
	database.DB.QueryRow("SELECT id FROM comments WHERE post_id = ?", postID).Scan(&commentID)

	token := "ctoklikes"
	exp := time.Now().Add(24 * time.Hour).Format(time.RFC3339)
	if _, err := database.DB.Exec("INSERT INTO sessions (token, user_id, expired_at) VALUES (?, ?, ?)", token, likerID, exp); err != nil {
		t.Fatalf("failed to insert session: %v", err)
	}

	form := url.Values{}
	form.Set("comment_id", fmt.Sprintf("%d", commentID))
	form.Set("type", "like")

	req := httptest.NewRequest(http.MethodPost, "/like-comment", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(&http.Cookie{Name: "session_token", Value: token, Path: "/"})

	rr := httptest.NewRecorder()
	handlers.LikeCommentHandler(rr, req)

	if rr.Result().StatusCode != http.StatusSeeOther {
		t.Fatalf("expected redirect on success, got %d", rr.Result().StatusCode)
	}

	var cnt int
	database.DB.QueryRow("SELECT COUNT(*) FROM reactions WHERE target_type = 'comment' AND target_id = ? AND user_id = ? AND reaction_type = 'like'", commentID, likerID).Scan(&cnt)
	if cnt != 1 {
		t.Fatalf("expected 1 reaction saved, found %d", cnt)
	}
}
