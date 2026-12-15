package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/return-err/kakeibo/internal/model"
)

var ErrNotFound = errors.New("not found")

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

func (s *Store) GetByID(ctx context.Context, id string) (*model.EntryResp, error) {
	var e model.EntryResp
	var date time.Time

	err := s.db.QueryRowContext(ctx, `
		SELECT id, transaction_date, description, status
		FROM journal_entries
		WHERE id = $1
	`, id).Scan(&e.ID, &date, &e.Description, &e.Status)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	e.TransactionDate = date.Format("2006-01-02")

	rows, err := s.db.QueryContext(ctx, `
		SELECT l.account_id, a.name, l.debit, l.credit		
		FROM journal_lines l
		JOIN accounts a ON a.id = l.account_id
		WHERE l.journal_entry_id = $1
	`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var l model.LineResp
		if err := rows.Scan(&l.AccountID, &l.AccountName, &l.Debit, &l.Credit); err != nil {
			return nil, err
		}
		e.Lines = append(e.Lines, l)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return &e, nil
}
