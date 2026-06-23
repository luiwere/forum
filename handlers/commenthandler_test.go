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

func setupTestDBForComment(t *testing.T) func() {
	t.Helper()
	oldWd, _ := os.Getwd()
	projRoot := filepath.Join(oldWd, "..")
	_ = os.Chdir(projRoot)

	tmp, err := os.CreateTemp("", "forum_test_comment_*.db")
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

func TestCreateCommentHandler_MissingPostID(t *testing.T) {
	teardown := setupTestDBForComment(t)
	defer teardown()

	req := httptest.NewRequest(http.MethodPost, "/create-comment", nil)
	rr := httptest.NewRecorder()

	handlers.CreateCommentHandler(rr, req)

	if rr.Result().StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for missing post id, got %d", rr.Result().StatusCode)
	}
}

func TestCreateCommentHandler_Unauthenticated(t *testing.T) {
	teardown := setupTestDBForComment(t)
	defer teardown()

	form := url.Values{}
	form.Set("post_id", "1")
	form.Set("content", "hello")

	req := httptest.NewRequest(http.MethodPost, "/create-comment", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	rr := httptest.NewRecorder()
	handlers.CreateCommentHandler(rr, req)

	if rr.Result().StatusCode != http.StatusSeeOther {
		t.Fatalf("expected redirect to login (303) for unauthenticated, got %d", rr.Result().StatusCode)
	}
}

func TestCreateCommentHandler_InvalidPostID(t *testing.T) {
	teardown := setupTestDBForComment(t)
	defer teardown()

	form := url.Values{}
	form.Set("post_id", "abc")
	form.Set("content", "hello")

	req := httptest.NewRequest(http.MethodPost, "/create-comment", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	rr := httptest.NewRecorder()
	handlers.CreateCommentHandler(rr, req)

	if rr.Result().StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid post id, got %d", rr.Result().StatusCode)
	}
}

func TestCreateCommentHandler_EmptyContent(t *testing.T) {
	teardown := setupTestDBForComment(t)
	defer teardown()


	_ = database.CreateUser("CUser", "cuser", "cuser@example.test", "pw")
	var uid int
	database.DB.QueryRow("SELECT id FROM users WHERE email = ?", "cuser@example.test").Scan(&uid)

	postID, err := database.CreatePost(uid, "p", "b")
	if err != nil {
		t.Fatalf("CreatePost failed: %v", err)
	}

	token := "ctoken1"
	exp := time.Now().Add(24 * time.Hour).Format(time.RFC3339)
	if _, err := database.DB.Exec("INSERT INTO sessions (token, user_id, expired_at) VALUES (?, ?, ?)", token, uid, exp); err != nil {
		t.Fatalf("failed to insert session: %v", err)
	}

	form := url.Values{}
	form.Set("post_id", fmt.Sprintf("%d", postID))
	form.Set("content", "   ")

	req := httptest.NewRequest(http.MethodPost, "/create-comment", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(&http.Cookie{Name: "session_token", Value: token, Path: "/"})

	rr := httptest.NewRecorder()
	handlers.CreateCommentHandler(rr, req)

	if rr.Result().StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for empty content, got %d", rr.Result().StatusCode)
	}
}

func TestCreateCommentHandler_Success(t *testing.T) {
	teardown := setupTestDBForComment(t)
	defer teardown()

	_ = database.CreateUser("CUser2", "cuser2", "cuser2@example.test", "pw")
	var uid int
	database.DB.QueryRow("SELECT id FROM users WHERE email = ?", "cuser2@example.test").Scan(&uid)

	postID, err := database.CreatePost(uid, "p2", "b2")
	if err != nil {
		t.Fatalf("CreatePost failed: %v", err)
	}

	token := "ctoken2"
	exp := time.Now().Add(24 * time.Hour).Format(time.RFC3339)
	if _, err := database.DB.Exec("INSERT INTO sessions (token, user_id, expired_at) VALUES (?, ?, ?)", token, uid, exp); err != nil {
		t.Fatalf("failed to insert session: %v", err)
	}

	form := url.Values{}
	form.Set("post_id", fmt.Sprintf("%d", postID))
	form.Set("content", "This is a comment")

	req := httptest.NewRequest(http.MethodPost, "/create-comment", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(&http.Cookie{Name: "session_token", Value: token, Path: "/"})

	rr := httptest.NewRecorder()
	handlers.CreateCommentHandler(rr, req)

	if rr.Result().StatusCode != http.StatusSeeOther {
		t.Fatalf("expected redirect on success, got %d", rr.Result().StatusCode)
	}

	var cnt int
	database.DB.QueryRow("SELECT COUNT(*) FROM comments WHERE post_id = ?", postID).Scan(&cnt)
	if cnt != 1 {
		t.Fatalf("expected 1 comment for post, found %d", cnt)
	}
}