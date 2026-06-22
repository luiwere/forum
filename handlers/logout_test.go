package handlers_test

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"forum/database"
	"forum/handlers"

	_ "github.com/mattn/go-sqlite3"
)

func setupTestDBForLogout(t *testing.T) (cleanup func()) {
	t.Helper()
	oldWd, _ := os.Getwd()
	projRoot := filepath.Join(oldWd, "..")
	_ = os.Chdir(projRoot)

	tmp, err := os.CreateTemp("", "forum_test_logout_*.db")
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

func TestLogoutHandler_RemovesSessionAndClearsCookie(t *testing.T) {
	teardown := setupTestDBForLogout(t)
	defer teardown()

	// create user and session
	_ = database.CreateUser("Lout", "logoutuser", "lout@example.test", "pw")
	var uid int
	database.DB.QueryRow("SELECT id FROM users WHERE email = ?", "lout@example.test").Scan(&uid)

	token := "logouttoken123"
	exp := time.Now().Add(24 * time.Hour).Format(time.RFC3339)
	if _, err := database.DB.Exec("INSERT INTO sessions (token, user_id, expired_at) VALUES (?, ?, ?)", token, uid, exp); err != nil {
		t.Fatalf("failed to insert session: %v", err)
	}

	// ensure session exists
	var cnt int
	database.DB.QueryRow("SELECT COUNT(*) FROM sessions WHERE token = ?", token).Scan(&cnt)
	if cnt != 1 {
		t.Fatalf("expected session to exist, found count=%d", cnt)
	}

	// call handler with cookie
	req := httptest.NewRequest(http.MethodGet, "/logout", nil)
	req.AddCookie(&http.Cookie{Name: "session_token", Value: token, Path: "/"})

	rr := httptest.NewRecorder()
	handlers.LogoutHandler(rr, req)

	res := rr.Result()
	defer res.Body.Close()

	// Expect redirect see other
	if res.StatusCode != http.StatusSeeOther {
		t.Fatalf("expected status %d got %d", http.StatusSeeOther, res.StatusCode)
	}

	// session should be removed
	database.DB.QueryRow("SELECT COUNT(*) FROM sessions WHERE token = ?", token).Scan(&cnt)
	if cnt != 0 {
		t.Fatalf("expected session to be removed, found count=%d", cnt)
	}

	// cookie cleared in response
	found := false
	for _, c := range res.Cookies() {
		if c.Name == "session_token" {
			// value should be empty and MaxAge negative to delete
			if c.Value == "" || c.MaxAge < 0 {
				found = true
				break
			}
		}
	}
	if !found {
		t.Fatalf("expected session_token cookie cleared in response")
	}
}
