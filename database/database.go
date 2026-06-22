package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/mattn/go-sqlite3"
	"golang.org/x/crypto/bcrypt"
)

var DB *sql.DB

// insertioin of user name  into the data base
func CreateUser(fullName, username, email, clearPassword string) error {
	// encrypt password using bcrypt
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(clearPassword), bcrypt.MinCost)
	if err != nil {
		return fmt.Errorf("failed to encrypt password: %w", err)
	}

	query := `
		INSERT INTO users (full_name, user_name, email, password) 
		VALUES (?, ?, ?, ?);
	`

	_, err = DB.Exec(query, fullName, username, email, string(hashedPassword))
	if err != nil {
		return fmt.Errorf("failed to insert user: %w", err)
	}

	return nil
}

func initDatabase(dsn string, schemapath string) {
	var err error
	DB, err = sql.Open("sqlite3", dsn)
	if err != nil {
		log.Fatalf("Error opening database file: %v", err)
	}

	err = DB.Ping()
	if err != nil {
		log.Fatalf("Database is unreachable: %v", err)
	}
	fmt.Println("connected to SQLite databse successfully!")

	schemaFile, err := os.ReadFile(schemapath)
	if err != nil {
		log.Fatalf("failed to build tables from schema: %v", err)
	}

	_, err = DB.Exec(string(schemaFile))
	if err != nil {
		log.Fatalf("failed to build tables from schema: %V", err)
	}
	fmt.Println("Database tables verified and built.")
}

func Database() {
	fmt.Println("starting Forum server system...")
	initDatabase("./forum.db?_foreign_keys=on", "database/schema.sql")
}


