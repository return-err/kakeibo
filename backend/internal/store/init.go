package store

import (
	"database/sql"
	"fmt"

	"github.com/return-err/kakeibo/internal/config"
)

func InitSQL() (*sql.DB, error) {
	cfg, err := config.LoadDBConfig()
	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable", cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.Name)

	db, err := sql.Open("pgx", connStr)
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
