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

func setupTestDBForHandlers(t *testing.T) (cleanup func()) {
	t.Helper()
	oldWd, _ := os.Getwd()
	projRoot := filepath.Join(oldWd, "..")
	_ = os.Chdir(projRoot)

	tmp, err := os.CreateTemp("", "forum_test_liked_*.db")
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

func TestGetLikedPostsByUser_DB(t *testing.T) {
	teardown := setupTestDBForHandlers(t)
	defer teardown()

	// create author and liker
	_ = database.CreateUser("Author", "author", "author@example.test", "pass1")
	_ = database.CreateUser("Liker", "liker", "liker@example.test", "pass2")

	// fetch user ids
	var authorID, likerID int
	database.DB.QueryRow("SELECT id FROM users WHERE email = ?", "author@example.test").Scan(&authorID)
	database.DB.QueryRow("SELECT id FROM users WHERE email = ?", "liker@example.test").Scan(&likerID)

	// create a post by author
	postID, err := database.CreatePost(authorID, "Liked Post", "This is a liked post")
	if err != nil {
		t.Fatalf("CreatePost failed: %v", err)
	}

	// liker likes the post
	if err := database.SaveReaction(likerID, int(postID), "post", "like"); err != nil {
		t.Fatalf("SaveReaction failed: %v", err)
	}

	posts, err := database.GetLikedPostsByUser(likerID)
	if err != nil {
		t.Fatalf("GetLikedPostsByUser failed: %v", err)
	}

	if len(posts) != 1 {
		t.Fatalf("expected 1 liked post, got %d", len(posts))
	}

	if posts[0].Title != "Liked Post" {
		t.Fatalf("expected post title 'Liked Post', got %q", posts[0].Title)
	}
}

func TestLikedPostsHandler_HTTP(t *testing.T) {
	teardown := setupTestDBForHandlers(t)
	defer teardown()

	// create author and liker
	_ = database.CreateUser("Author", "author", "author2@example.test", "pass1")
	_ = database.CreateUser("Liker", "liker", "liker2@example.test", "pass2")

	// get IDs
	var authorID, likerID int
	database.DB.QueryRow("SELECT id FROM users WHERE email = ?", "author2@example.test").Scan(&authorID)
	database.DB.QueryRow("SELECT id FROM users WHERE email = ?", "liker2@example.test").Scan(&likerID)

	// create post and like it
	postID, err := database.CreatePost(authorID, "Handler Liked Post", "body")
	if err != nil {
		t.Fatalf("CreatePost failed: %v", err)
	}
	if err := database.SaveReaction(likerID, int(postID), "post", "like"); err != nil {
		t.Fatalf("SaveReaction failed: %v", err)
	}

	// create session token for liker
	token := "testtoken123"
	exp := time.Now().Add(24 * time.Hour).Format(time.RFC3339)
	if _, err := database.DB.Exec("INSERT INTO sessions (token, user_id, expired_at) VALUES (?, ?, ?)", token, likerID, exp); err != nil {
		t.Fatalf("failed to insert session: %v", err)
	}

	// build request with cookie
	req := httptest.NewRequest(http.MethodGet, "/likedposts", nil)
	req.AddCookie(&http.Cookie{Name: "session_token", Value: token, Path: "/"})

	rr := httptest.NewRecorder()
	handlers.LikedPostsHandler(rr, req)

	res := rr.Result()
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200 got %d", res.StatusCode)
	}

	body := rr.Body.String()
	if !strings.Contains(body, "Handler Liked Post") {
		t.Fatalf("expected response body to contain post title, got: %s", body)
	}
}
