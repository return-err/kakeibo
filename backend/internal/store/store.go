package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/return-err/kakeibo/internal/model"
)

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) Create(ctx context.Context, req *model.CreateEntryReq, date time.Time) (string, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()

	var entryID string
	err = tx.QueryRowContext(ctx, `
		INSERT INTO journal_entries (transaction_date, description)
		VALUES ($1, $2)
		RETURNING id
	`, date, req.Description).Scan(&entryID)
	if err != nil {
		return "", err
	}

	for _, l := range req.Lines {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO journal_lines (journal_entry_id, account_id, debit, credit)	
			VALUES ($1, $2, $3, $4)
		`, entryID, l.AccountID, l.Debit, l.Credit)
		if err != nil {
			return "", err
		}
	}

	if err := tx.Commit(); err != nil {
		return "", err
	}

	return entryID, nil
}
