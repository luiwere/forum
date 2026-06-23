package handlers_test

import (
	"database/sql"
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

func setupTestDBForPostHandler(t *testing.T) func() {
	t.Helper()
	oldWd, _ := os.Getwd()
	projRoot := filepath.Join(oldWd, "..")
	_ = os.Chdir(projRoot)

	tmp, err := os.CreateTemp("", "forum_test_post_*.db")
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

func TestPostHandler_GET(t *testing.T) {
	teardown := setupTestDBForPostHandler(t)
	defer teardown()

	req := httptest.NewRequest(http.MethodGet, "/createpost", nil)
	rr := httptest.NewRecorder()

	handlers.PostHandler(rr, req)

	res := rr.Result()
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 got %d", res.StatusCode)
	}

	body := rr.Body.String()
	if !strings.Contains(body, "New post") && !strings.Contains(body, "Create Post") {
		t.Fatalf("expected create post page content, got: %s", body)
	}
}



func TestPostHandler_POST_Validation(t *testing.T) {
	teardown := setupTestDBForPostHandler(t)
	defer teardown()

	// create user and session
	_ = database.CreateUser("VUser", "vuser", "vuser@example.test", "pw")
	var uid int
	database.DB.QueryRow("SELECT id FROM users WHERE email = ?", "vuser@example.test").Scan(&uid)
	token := "vtoken"
	exp := time.Now().Add(24 * time.Hour).Format(time.RFC3339)
	if _, err := database.DB.Exec("INSERT INTO sessions (token, user_id, expired_at) VALUES (?, ?, ?)", token, uid, exp); err != nil {
		t.Fatalf("failed to insert session: %v", err)
	}

	form := url.Values{}
	form.Set("title", "x") // too short
	form.Set("category", "")
	form.Set("content", "")

	req := httptest.NewRequest(http.MethodPost, "/createpost", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(&http.Cookie{Name: "session_token", Value: token, Path: "/"})

	rr := httptest.NewRecorder()
	handlers.PostHandler(rr, req)

	res := rr.Result()
	defer res.Body.Close()

	if res.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 Unprocessable Entity for validation errors, got %d", res.StatusCode)
	}

	if !strings.Contains(rr.Body.String(), "Fix errors below") {
		t.Fatalf("expected error message in response body, got: %s", rr.Body.String())
	}
}
