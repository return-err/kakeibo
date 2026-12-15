package store

import "database/sql"

func createTestTable(db *sql.DB) error {
	createSQL := `
	CREATE TABLE IF NOT EXISTS expenses (
		id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
		account_type VARCHAR(50) NOT NULL,
		normal_balance NUMERIC(15, 2) NOT NULL DEFAULT 0.00
	)
	`
	_, err := db.Exec(createSQL)
	return err
}
