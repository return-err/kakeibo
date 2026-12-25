package postgres

import (
	"context"
	"time"

	"github.com/return-err/kakeibo/internal/ledger/app"
)

func (r *EntryReader) ListByDateRange(ctx context.Context, from, to time.Time) ([]app.EntryView, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT e.id, e.transaction_date, e.description, e.status, l.account_id, a.name, l.debit, l.credit
		FROM journal_entries e
		JOIN journal_lines l ON l.journal_entry_id = e.id
		JOIN accounts a ON a.id = l.account_id
		WHERE e.transaction_date >= $1 AND e.transaction_date < $2
		ORDER BY e.transaction_date DESC, e.created_at DESC, e.id, l.debit DESC
	`, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []app.EntryView
	for rows.Next() {
		var e app.EntryView
		var l app.LineView
		if err := rows.Scan(&e.ID, &e.Date, &e.Description, &e.Status, &l.AccountID, &l.AccountName, &l.Debit, &l.Credit); err != nil {
			return nil, err
		}

		if n := len(entries); n == 0 || entries[n-1].ID != e.ID {
			entries = append(entries, e)
		}
		last := &entries[len(entries)-1]
		last.Lines = append(last.Lines, l)
	}
	return entries, rows.Err()
}

func (r *EntryReader) ListAccounts(ctx context.Context) ([]app.AccountView, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT a.id, a.code, a.name, a.account_type, COALESCE(a.parent_id::text, ''), NOT EXISTS (SELECT 1 FROM accounts c WHERE c.parent_id = a.id)
		FROM accounts a
		ORDER BY a.code
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []app.AccountView
	for rows.Next() {
		var a app.AccountView
		if err := rows.Scan(&a.ID, &a.Code, &a.Name, &a.Type, &a.ParentID, &a.Selectable); err != nil {
			return nil, err
		}
		accounts = append(accounts, a)
	}
	return accounts, rows.Err()
}
