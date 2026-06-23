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

func setupTestDBForReaction(t *testing.T) func() {
	t.Helper()
	oldWd, _ := os.Getwd()
	projRoot := filepath.Join(oldWd, "..")
	_ = os.Chdir(projRoot)

	tmp, err := os.CreateTemp("", "forum_test_react_*.db")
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

func TestLikeHandler_MethodNotAllowed(t *testing.T) {
	teardown := setupTestDBForReaction(t)
	defer teardown()

	req := httptest.NewRequest(http.MethodGet, "/like", nil)
	rr := httptest.NewRecorder()

	handlers.LikeHandler(rr, req)

	if rr.Result().StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", rr.Result().StatusCode)
	}
}

func TestLikeHandler_Unauthenticated(t *testing.T) {
	teardown := setupTestDBForReaction(t)
	defer teardown()

	form := url.Values{}
	form.Set("post_id", "1")
	form.Set("type", "like")

	req := httptest.NewRequest(http.MethodPost, "/like", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	rr := httptest.NewRecorder()
	handlers.LikeHandler(rr, req)

	if rr.Result().StatusCode != http.StatusSeeOther {
		t.Fatalf("expected redirect to login for unauthenticated, got %d", rr.Result().StatusCode)
	}
}

func TestLikeHandler_InvalidPostID(t *testing.T) {
	teardown := setupTestDBForReaction(t)
	defer teardown()

	form := url.Values{}
	form.Set("post_id", "abc")
	form.Set("type", "like")

	req := httptest.NewRequest(http.MethodPost, "/like", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	
	token := "rtok"
	req.AddCookie(&http.Cookie{Name: "session_token", Value: token, Path: "/"})
	_ = database.CreateUser("RUser", "ruser", "ruser@example.test", "pw")
	var uid int
	database.DB.QueryRow("SELECT id FROM users WHERE email = ?", "ruser@example.test").Scan(&uid)
	database.DB.Exec("INSERT INTO sessions (token, user_id, expired_at) VALUES (?, ?, ?)", token, uid, time.Now().Add(24*time.Hour).Format(time.RFC3339))

	rr := httptest.NewRecorder()
	handlers.LikeHandler(rr, req)

	if rr.Result().StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid post id, got %d", rr.Result().StatusCode)
	}
}

func TestLikeHandler_Success(t *testing.T) {
	teardown := setupTestDBForReaction(t)
	defer teardown()

	_ = database.CreateUser("AUser", "auser", "auser@example.test", "pw")
	_ = database.CreateUser("Liker", "liker", "likerr@example.test", "pw")

	var authorID, likerID int
	database.DB.QueryRow("SELECT id FROM users WHERE email = ?", "auser@example.test").Scan(&authorID)
	database.DB.QueryRow("SELECT id FROM users WHERE email = ?", "likerr@example.test").Scan(&likerID)

	postID, err := database.CreatePost(authorID, "React Post", "body")
	if err != nil {
		t.Fatalf("CreatePost failed: %v", err)
	}

	token := "rtoken2"
	exp := time.Now().Add(24 * time.Hour).Format(time.RFC3339)
	if _, err := database.DB.Exec("INSERT INTO sessions (token, user_id, expired_at) VALUES (?, ?, ?)", token, likerID, exp); err != nil {
		t.Fatalf("failed to insert session: %v", err)
	}

	form := url.Values{}
	form.Set("post_id", fmt.Sprintf("%d", postID))
	form.Set("type", "like")

	req := httptest.NewRequest(http.MethodPost, "/like", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(&http.Cookie{Name: "session_token", Value: token, Path: "/"})

	rr := httptest.NewRecorder()
	handlers.LikeHandler(rr, req)

	if rr.Result().StatusCode != http.StatusSeeOther {
		t.Fatalf("expected redirect on success, got %d", rr.Result().StatusCode)
	}

	var cnt int
	database.DB.QueryRow("SELECT COUNT(*) FROM reactions WHERE target_type='post' AND target_id = ? AND user_id = ? AND reaction_type='like'", postID, likerID).Scan(&cnt)
	if cnt != 1 {
		t.Fatalf("expected 1 reaction saved, found %d", cnt)
	}
}
