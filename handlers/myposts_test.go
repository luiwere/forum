package handlers_test

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"forum/database"
	"forum/handlers"

	_ "github.com/mattn/go-sqlite3"
)

func setupTestDBForMyPosts(t *testing.T) func() {
	t.Helper()
	oldWd, _ := os.Getwd()
	projRoot := filepath.Join(oldWd, "..")
	_ = os.Chdir(projRoot)

	tmp, err := os.CreateTemp("", "forum_test_myposts_*.db")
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

func TestGetPostsByUser_DB(t *testing.T) {
	teardown := setupTestDBForMyPosts(t)
	defer teardown()

	_ = database.CreateUser("Alice", "alice", "alice@test", "pw1")
	_ = database.CreateUser("Bob", "bob", "bob@test", "pw2")

	var aliceID, bobID int
	database.DB.QueryRow("SELECT id FROM users WHERE email = ?", "alice@test").Scan(&aliceID)
	database.DB.QueryRow("SELECT id FROM users WHERE email = ?", "bob@test").Scan(&bobID)

	if _, err := database.CreatePost(aliceID, "Alice Post 1", "body1"); err != nil {
		t.Fatalf("CreatePost failed: %v", err)
	}
	if _, err := database.CreatePost(aliceID, "Alice Post 2", "body2"); err != nil {
		t.Fatalf("CreatePost failed: %v", err)
	}
	if _, err := database.CreatePost(bobID, "Bob Post", "body3"); err != nil {
		t.Fatalf("CreatePost failed: %v", err)
	}

	posts, err := database.GetPostsByUser(aliceID)
	if err != nil {
		t.Fatalf("GetPostsByUser failed: %v", err)
	}

	if len(posts) != 2 {
		t.Fatalf("expected 2 posts for alice, got %d", len(posts))
	}

	for _, p := range posts {
		if p.AuthorUsername == "bob" {
			t.Fatalf("expected no posts by bob in alice result")
		}
	}
}

func TestMyPostsHandler_HTTP(t *testing.T) {
	teardown := setupTestDBForMyPosts(t)
	defer teardown()

	_ = database.CreateUser("Carol", "carol", "carol@test", "pw")
	var carolID int
	database.DB.QueryRow("SELECT id FROM users WHERE email = ?", "carol@test").Scan(&carolID)
	postID, err := database.CreatePost(carolID, "Carol's Post", "content")
	if err != nil {
		t.Fatalf("CreatePost failed: %v", err)
	}

	token := "caroltoken"
	exp := time.Now().Add(24 * time.Hour).Format(time.RFC3339)
	if _, err := database.DB.Exec("INSERT INTO sessions (token, user_id, expired_at) VALUES (?, ?, ?)", token, carolID, exp); err != nil {
		t.Fatalf("failed to insert session: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/myposts", nil)
	req.AddCookie(&http.Cookie{Name: "session_token", Value: token, Path: "/"})

	rr := httptest.NewRecorder()
	handlers.MyPostsHandler(rr, req)

	res := rr.Result()
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 got %d", res.StatusCode)
	}

	body := rr.Body.String()
	if !strings.Contains(body, "Carol's Post") && !strings.Contains(body, "Carol&#39;s Post") {
		t.Fatalf("expected response to include post title, got: %s", body)
	}

	var cnt int
	database.DB.QueryRow("SELECT COUNT(*) FROM posts WHERE id = ?", postID).Scan(&cnt)
	if cnt != 1 {
		t.Fatalf("expected post count 1, got %d", cnt)
	}
}
