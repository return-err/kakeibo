package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/return-err/kakeibo/internal/ledger/domain"
	"github.com/shopspring/decimal"
)

var _ domain.EntryRepository = (*EntryRepository)(nil)

type EntryRepository struct {
	db *sql.DB
}

func NewEntryRepository(db *sql.DB) *EntryRepository {
	return &EntryRepository{db: db}
}

func (r *EntryRepository) Save(ctx context.Context, e *domain.JournalEntry) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
		INSERT INTO journal_entries (id, transaction_date, description, status)	
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (id) DO UPDATE
		SET transaction_date = EXCLUDED.transaction_date, description = EXCLUDED.description, status = EXCLUDED.status
	`, e.ID(), e.Date(), e.Description(), string(e.Status()))
	if err != nil {
		return err
	}

	if _, err := tx.ExecContext(ctx, `
		DELETE FROM journal_lines WHERE journal_entry_id = $1	
	`, e.ID()); err != nil {
		return err
	}

	for _, l := range e.Lines() {
		debit, credit := decimal.Zero, decimal.Zero
		if l.Side() == domain.Debit {
			debit = l.Amount()
		} else {
			credit = l.Amount()
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO journal_lines (journal_entry_id, account_id, debit, credit)	
			VALUES ($1, $2, $3, $4)
		`, e.ID(), l.AccountID(), debit, credit); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *EntryRepository) Find(ctx context.Context, id string) (*domain.JournalEntry, error) {
	var (
		date        time.Time
		description string
		status      string
	)
	err := r.db.QueryRowContext(ctx, `
		SELECT transaction_date, description, status	
		FROM journal_entries
		WHERE id = $1
	`, id).Scan(&date, &description, &status)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT account_id, debit, credit	
		FROM journal_lines
		WHERE journal_entry_id = $1
	`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var lines []domain.Line
	for rows.Next() {
		var (
			accountID string
			debit     decimal.Decimal
			credit    decimal.Decimal
		)

		err := rows.Scan(&accountID, &debit, &credit)
		if err != nil {
			return nil, err
		}

		var (
			side   domain.Side
			amount decimal.Decimal
		)
		switch {
		case debit.IsPositive() && !credit.IsPositive():
			side, amount = domain.Debit, debit
		case credit.IsPositive() && !debit.IsPositive():
			side, amount = domain.Credit, credit
		default:
			return nil, fmt.Errorf("invalid journal line amounts for entry %s: debit=%s credit=%s", id, debit, credit)
		}

		line, err := domain.NewLine(accountID, side, amount)
		if err != nil {
			return nil, err
		}
		lines = append(lines, line)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return domain.RestoreJournalEntry(id, date, description, domain.EntryStatus(status), lines)
}
