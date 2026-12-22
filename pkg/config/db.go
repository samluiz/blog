package config

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/tursodatabase/libsql-client-go/libsql"
	"golang.org/x/crypto/bcrypt"
)

const adminBcryptCost = 12

var createTableStatement = `
CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL,
    username TEXT NOT NULL,
    password TEXT NOT NULL,
    is_admin BOOLEAN DEFAULT 0,
    avatar TEXT DEFAULT '',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS external_users (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	provider_id INTEGER NOT NULL,
	name TEXT NOT NULL,
	username TEXT NOT NULL,
	avatar TEXT DEFAULT '',
	provider TEXT NOT NULL,
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS articles (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title TEXT NOT NULL,
    slug TEXT NOT NULL UNIQUE,
    slug_id TEXT NOT NULL DEFAULT '',
    content TEXT DEFAULT '',
    tags TEXT DEFAULT '',
    author_id INTEGER NOT NULL,
    visibility TEXT DEFAULT 'PRIVATE',
    is_published BOOLEAN DEFAULT FALSE,
    published_at TEXT DEFAULT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS comments (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    content TEXT DEFAULT '',
    article_id INTEGER NOT NULL,
    author_id INTEGER NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
`

func NewConnection() (*sqlx.DB, error) {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return nil, fmt.Errorf("DATABASE_URL is not set")
	}
	authToken := os.Getenv("TURSO_AUTH_TOKEN")

	tursoURL := url
	if authToken != "" {
		tursoURL = fmt.Sprintf("%s?auth_token=%s", url, authToken)
	}

	db, err := sqlx.Connect("libsql", tursoURL)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)

	if err := initTables(db); err != nil {
		_ = db.Close()
		return nil, err
	}

	return db, nil
}

func initUser(db *sqlx.DB) error {
	name := os.Getenv("ADMIN_NAME")
	username := os.Getenv("ADMIN_USERNAME")
	rawPassword := os.Getenv("ADMIN_PASSWORD")

	if username == "" || rawPassword == "" {
		log.Println("WARNING: ADMIN_USERNAME or ADMIN_PASSWORD is empty; skipping admin user seed")
		return nil
	}
	if name == "" {
		name = username
	}

	var userExists bool
	err := db.Get(&userExists, "SELECT EXISTS (SELECT 1 FROM users WHERE username = ?)", username)
	if err != nil {
		log.Printf("Error checking if user exists: %v", err)
		return err
	}

	if userExists {
		log.Println("Admin user already exists")
		return nil
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(rawPassword), adminBcryptCost)
	if err != nil {
		log.Printf("Error hashing password: %v", err)
		return err
	}

	_, err = db.Exec("INSERT INTO users (name, username, password, is_admin) VALUES (?, ?, ?, ?)", name, username, string(hashed), true)
	if err != nil {
		log.Printf("Error creating admin user: %v", err)
		return err
	}
	return nil
}

func initTables(db *sqlx.DB) error {
	log.Println("Initializing tables...")

	_, err := db.Exec(createTableStatement)
	if err != nil {
		log.Printf("Error creating tables: %v", err)
		return err
	}

	return initUser(db)
}
