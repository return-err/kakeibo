package store

import (
	"database/sql"
	"fmt"
)

func InitSQL() (*sql.DB, error) {
	db, err := sql.Open("sqlite", "kakeibo.db")
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}
	err = createSqlite(db)
	if err != nil {
		return nil, fmt.Errorf("failed to open database file: %w", err)
	}

	return db, nil
}

func createSqlite(db *sql.DB) error {
	createSQL := `
	CREATE TABLE IF NOT EXISTS expenses (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		amount INTEGER NOT NULL,
		category TEXT NOT NULL,
		date TEXT NOT NULL
	)
	`
	_, err := db.Exec(createSQL)
	return err
}
