package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/return-err/kakeibo/internal/ledger/domain"
)

var _ domain.AccountRepository = (*AccountRepository)(nil)

type AccountRepository struct {
	db *sql.DB
}

func NewAccountRepository(db *sql.DB) *AccountRepository {
	return &AccountRepository{db: db}
}

func (r *AccountRepository) FindByIDs(ctx context.Context, ids []string) ([]*domain.Account, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	placeholders := make([]string, len(ids))
	args := make([]any, len(ids))
	for i, id := range ids {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
		args[i] = id
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT id, code, name, account_type, COALESEC(parent_id::text, '')
		FROM accounts
		WHERE id IN (`+strings.Join(placeholders, ", ")+`)
	`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []*domain.Account
	for rows.Next() {
		var id, code, name, accountType, parentID string
		if err := rows.Scan(&id, &code, &name, &accountType, &parentID); err != nil {
			return nil, err
		}
		a, err := domain.RestoreAccount(id, code, name, domain.AccountType(accountType), parentID)
		if err != nil {
			return nil, err
		}
		accounts = append(accounts, a)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return accounts, nil
}
