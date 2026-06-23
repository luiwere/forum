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

func setupTestDBForRegister(t *testing.T) func() {
	t.Helper()
	oldWd, _ := os.Getwd()
	projRoot := filepath.Join(oldWd, "..")
	_ = os.Chdir(projRoot)

	tmp, err := os.CreateTemp("", "forum_test_register_*.db")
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

func TestRegisterGET(t *testing.T) {
	teardown := setupTestDBForRegister(t)
	defer teardown()

	req := httptest.NewRequest(http.MethodGet, "/register", nil)
	rr := httptest.NewRecorder()

	handlers.RegisterHandler(rr, req)

	res := rr.Result()
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200 got %d", res.StatusCode)
	}

	if !strings.Contains(rr.Body.String(), "Register") && !strings.Contains(rr.Body.String(), "Register") {
		t.Fatalf("expected register page content, got: %s", rr.Body.String())
	}
}

func TestRegisterPostSuccess(t *testing.T) {
	teardown := setupTestDBForRegister(t)
	defer teardown()

	form := url.Values{}
	form.Set("username", "newuser")
	form.Set("email", "newuser@example.test")
	form.Set("password", "pass123")
	form.Set("confirm_password", "pass123")

	req := httptest.NewRequest(http.MethodPost, "/register", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	rr := httptest.NewRecorder()
	handlers.RegisterHandler(rr, req)

	res := rr.Result()
	defer res.Body.Close()

	if res.StatusCode != http.StatusSeeOther {
		t.Fatalf("expected redirect status %d got %d", http.StatusSeeOther, res.StatusCode)
	}


	var id int
	err := database.DB.QueryRow("SELECT id FROM users WHERE email = ?", "newuser@example.test").Scan(&id)
	if err != nil {
		t.Fatalf("expected user to be created, db query error: %v", err)
	}
}

func TestRegisterPostValidation(t *testing.T) {
	teardown := setupTestDBForRegister(t)
	defer teardown()


	form := url.Values{}
	form.Set("username", "x")
	form.Set("email", "")
	form.Set("password", "")
	form.Set("confirm_password", "")

	req := httptest.NewRequest(http.MethodPost, "/register", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	rr := httptest.NewRecorder()
	handlers.RegisterHandler(rr, req)

	res := rr.Result()
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200 got %d", res.StatusCode)
	}

	if !strings.Contains(rr.Body.String(), "All fields are required") {
		t.Fatalf("expected validation error message, got: %s", rr.Body.String())
	}
}

