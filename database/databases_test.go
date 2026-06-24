package database

import (
	"testing"
	"fmt"
)

func TestCreateUser(t *testing.T) {
	initDatabase("file::memory:?cache=shared", "schema.sql")
	defer DB.Close()

	fullname := "John Doe"
	username := "johndoe"
	email := "john@example.com"
	password := "securepassword123"

	err := CreateUser(fullname,username, email, password)
	if err != nil {
		t.Fatalf("CreateUser failed : %v", err)
		return
	} else {
		fmt.Println("test passed")
		return
	}
}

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