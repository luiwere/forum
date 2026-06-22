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

