package postgres

import (
	"context"
	"database/sql"
	"errors"

	"github.com/return-err/kakeibo/internal/ledger/app"
	"github.com/return-err/kakeibo/internal/ledger/domain"
)

var _ app.EntryReader = (*EntryReader)(nil)

type EntryReader struct {
	db *sql.DB
}

func NewEntryReader(db *sql.DB) *EntryReader {
	return &EntryReader{db: db}
}

func (r *EntryReader) GetByID(ctx context.Context, id string) (*app.EntryView, error) {
	var v app.EntryView

	err := r.db.QueryRowContext(ctx, `
		SELECT id, transaction_date, description, status
		FROM journal_entries
		WHERE id = $1	
	`, id).Scan(&v.ID, &v.Date, &v.Description, &v.Status)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	rows, err := r.db.QueryContext(ctx, `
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
		var l app.LineView
		if err := rows.Scan(&l.AccountID, &l.AccountName, &l.Debit, &l.Credit); err != nil {
			return nil, err
		}
		v.Lines = append(v.Lines, l)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return &v, nil
}
