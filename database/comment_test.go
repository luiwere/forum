package database

import (
	"testing"
	"fmt"
)

func TestCreateComment(t *testing.T) {
	initDatabase("file::memory:?cache=shared", "schema.sql")
	defer DB.Close()

	userID := 1
	postID := 1
	content := "This is a test comment."

	err := CreateComment(userID, postID, content)
	if err != nil {
		t.Fatalf("CreateComment failed: %v", err)
		return
	} else {
		fmt.Println("test passed")
		return
	}
}