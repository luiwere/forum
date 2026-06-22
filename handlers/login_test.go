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

	"forum/database"
	"forum/handlers"

	_ "github.com/mattn/go-sqlite3"
)

func setupTestDB(t *testing.T) func() {
	t.Helper()
	// save current dir and chdir to project root so templates paths resolve
	oldWd, _ := os.Getwd()
	projRoot := filepath.Join(oldWd, "..")
	_ = os.Chdir(projRoot)

	tmp, err := os.CreateTemp("", "forum_test_login_*.db")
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
		t.Fatalf("failed to read schema.sql at %s: %v", schemaPath, err)
	}

	if _, err := database.DB.Exec(string(schema)); err != nil {
		t.Fatalf("failed to exec schema: %v", err)
	}

	return func() {
		database.DB.Close()
		os.Remove(tmp.Name())
		// restore working dir
		_ = os.Chdir(oldWd)
	}
}

func TestLoginSuccess(t *testing.T) {
	teardown := setupTestDB(t)
	defer teardown()

	// create user
	email := "login@test.example"
	password := "s3cret"
	if err := database.CreateUser("Full", "loginuser", email, password); err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}

	form := url.Values{}
	form.Set("email", email)
	form.Set("password", password)

	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	rr := httptest.NewRecorder()

	handlers.LoginHandler(rr, req)

	res := rr.Result()
	defer res.Body.Close()

	if res.StatusCode != http.StatusSeeOther {
		t.Fatalf("expected status %d got %d", http.StatusSeeOther, res.StatusCode)
	}

	// cookie should be set
	found := false
	for _, c := range res.Cookies() {
		if c.Name == "session_token" && c.Value != "" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected session_token cookie to be set")
	}
}

func TestLoginInvalidCredentials(t *testing.T) {
	teardown := setupTestDB(t)
	defer teardown()

	// create user with known password
	email := "bad@test.example"
	password := "rightpass"
	if err := database.CreateUser("Full", "baduser", email, password); err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}

	// attempt login with wrong password
	form := url.Values{}
	form.Set("email", email)
	form.Set("password", "wrongpass")

	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	rr := httptest.NewRecorder()
	handlers.LoginHandler(rr, req)

	res := rr.Result()
	defer res.Body.Close()

	// renderLoginError writes the template and should respond with 200 (template rendered)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected status %d got %d", http.StatusOK, res.StatusCode)
	}

	body := rr.Body.String()
	if !strings.Contains(body, "Invalid email or password") {
		t.Fatalf("expected error message in response body, got: %s", body)
	}
}
