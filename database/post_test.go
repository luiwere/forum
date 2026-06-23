package database

import (
	"testing"
	"fmt"
)

func TestCreatePost(t *testing.T) {
	initDatabase("file::memory:?cache=shared", "schema.sql")
	defer DB.Close()

	userID := 1
	title := "My first post"
	content := "This is the content of my first post."

	postID, err := CreatePost(userID, title, content)
	if err != nil {
		t.Fatalf("CreatePost failed: %v", err)
		return
	} else {
		fmt.Println("test passed, postID:", postID)
		return
	}
}
