package handlers_test

import (
	"database/sql"
	"os"
	"testing"

	"forum/database"

	_ "github.com/mattn/go-sqlite3"
)

func TestCreateAndListCategories(t *testing.T) {
	// create temp sqlite file
	tmp, err := os.CreateTemp("", "forum_test_*.db")
	if err != nil {
		t.Fatalf("failed to create temp db: %v", err)
	}
	_ = tmp.Close()
	defer os.Remove(tmp.Name())

	db, err := sql.Open("sqlite3", tmp.Name()+"?_foreign_keys=on")
	if err != nil {
		t.Fatalf("failed to open sqlite db: %v", err)
	}
	defer db.Close()

	// use the package DB for functions under test
	database.DB = db

	// load schema (relative to project root from handlers package)
	schemaPath := "../database/schema.sql"
	schema, err := os.ReadFile(schemaPath)
	if err != nil {
		t.Fatalf("failed to read schema.sql at %s: %v", schemaPath, err)
	}

	if _, err := database.DB.Exec(string(schema)); err != nil {
		t.Fatalf("failed to exec schema: %v", err)
	}

	// create a category
	if err := database.CreateCategory("TestCategory"); err != nil {
		t.Fatalf("CreateCategory failed: %v", err)
	}

	// verify GetAllCategories returns the category
	cats, err := database.GetAllCategories()
	if err != nil {
		t.Fatalf("GetAllCategories failed: %v", err)
	}

	found := false
	for _, c := range cats {
		if c == "TestCategory" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected TestCategory in GetAllCategories result, got: %v", cats)
	}

	// verify GetCategoriesForForm returns the category in the map values
	m, err := database.GetCategoriesForForm()
	if err != nil {
		t.Fatalf("GetCategoriesForForm failed: %v", err)
	}

	found = false
	for _, v := range m {
		if v == "TestCategory" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected TestCategory in GetCategoriesForForm map, got: %v", m)
	}
}

func TestCreateDuplicateCategory(t *testing.T) {
	// setup fresh temp DB
	tmp, err := os.CreateTemp("", "forum_test_dup_*.db")
	if err != nil {
		t.Fatalf("failed to create temp db: %v", err)
	}
	_ = tmp.Close()
	defer os.Remove(tmp.Name())

	db, err := sql.Open("sqlite3", tmp.Name()+"?_foreign_keys=on")
	if err != nil {
		t.Fatalf("failed to open sqlite db: %v", err)
	}
	defer db.Close()

	database.DB = db

	schemaPath := "../database/schema.sql"
	schema, err := os.ReadFile(schemaPath)
	if err != nil {
		t.Fatalf("failed to read schema.sql: %v", err)
	}

	if _, err := database.DB.Exec(string(schema)); err != nil {
		t.Fatalf("failed to exec schema: %v", err)
	}

	// create first category
	if err := database.CreateCategory("DupCategory"); err != nil {
		t.Fatalf("initial CreateCategory failed: %v", err)
	}

	// create duplicate - expect an error due to UNIQUE constraint
	if err := database.CreateCategory("DupCategory"); err == nil {
		t.Fatalf("expected error when creating duplicate category, got nil")
	}

	// ensure only one entry exists
	cats, err := database.GetAllCategories()
	if err != nil {
		t.Fatalf("GetAllCategories failed: %v", err)
	}

	count := 0
	for _, c := range cats {
		if c == "DupCategory" {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("expected 1 DupCategory, found %d in %v", count, cats)
	}
}

