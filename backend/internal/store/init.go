package store

import (
	"database/sql"
	"fmt"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/return-err/kakeibo/internal/config"
)

func InitSQL() (*sql.DB, error) {
	cfg, err := config.LoadDBConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to load db config: %w", err)
	}
	if cfg == nil {
		return nil, fmt.Errorf("db config is nil")
	}

	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable", cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.Name)

	db, err := sql.Open("pgx", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	err = createTestTable(db)
	if err != nil {
		return nil, fmt.Errorf("failed to open database file: %w", err)
	}
	return db, nil
}
