package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/return-err/kakeibo/internal/ledger/domain"
)

func (r *AccountRepository) FindParentIDs(ctx context.Context, ids []string) ([]string, error) {
	var out []string
	for _, id := range ids {
		n, err := r.CountChildren(ctx, id)
		if err != nil {
			return nil, err
		}
		if n > 0 {
			out = append(out, id)
		}
	}
	return out, nil
}

func (r *AccountRepository) CountChildren(ctx context.Context, parentID string) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM accounts WHERE parent_id = $1
	`, parentID).Scan(&n)
	return n, err
}

func (r *AccountRepository) Add(ctx context.Context, a *domain.Account) error {
	balance := "DEBIT"
	if a.NormalBalance() == domain.Credit {
		balance = "CREDIT"
	}

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO accounts (id, code, name, account_type, normal_balance, parent_id)	
		VALUES ($1, $2, $3, $4, $5, NULLIF($6, '')::uuid)
	`, a.ID(), a.Code(), a.Name(), string(a.Type()), balance, a.ParentID())

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return fmt.Errorf("%w: account name already exists", domain.ErrInvalid)
	}
	return err
}
