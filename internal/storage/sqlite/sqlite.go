package sqlite

import (
	"database/sql"
	"fmt"
)

type Storage struct {
	Db *sql.DB
}

func New(storagePath string) (*Storage, error) {

	db, err := sql.Open("sqlite3", storagePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	if err := createTables(db); err != nil {
		return nil, fmt.Errorf("failed to create tables: %w", err)
	}

	return &Storage{Db: db}, nil
}

func createTables(db *sql.DB) error {
	query := `
	CREATE TABLE IF NOT EXISTS students (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			email TEXT NOT NULL UNIQUE,
			age INTEGER NOT NULL,
			father_name TEXT NOT NULL,
			mother_name TEXT NOT NULL,
			guardian_phone TEXT NOT NULL
	);

	`

	_, err := db.Exec(query)
	if err != nil {
		return fmt.Errorf("failed to create students table: %w", err)
	}

	return nil
}
