package postgres

import (
	"context"

	"github.com/return-err/kakeibo/internal/ledger/app"
	"github.com/return-err/kakeibo/internal/ledger/domain"
)

var _ app.AccountInitializer = (*AccountRepository)(nil)

func (r *AccountRepository) CreateIfEmpty(ctx context.Context, accounts []*domain.Account) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var exists bool
	if err := tx.QueryRowContext(ctx, `
		SELECT EXISTS (SELECT 1 FROM accounts)	
	`).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return nil
	}

	for _, a := range accounts {
		balance := "DEBIT"
		if a.NormalBalance() == domain.Credit {
			balance = "CREDIT"
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO accounts (id, code, name, account_type, normal_balance)	
			VALUES ($1, $2, $3, $4, $5)
		`, a.ID(), a.Code(), a.Name(), string(a.Type()), balance); err != nil {
			return err
		}
	}

	return tx.Commit()
}
