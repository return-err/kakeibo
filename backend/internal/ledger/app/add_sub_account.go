package app

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/return-err/kakeibo/internal/ledger/domain"
)

func (s *EntryService) AddSubAccount(ctx context.Context, parentID, name string) (string, error) {
	u, err := uuid.Parse(parentID)
	if err != nil {
		return "", fmt.Errorf("%w: parent_id is not a valid id", domain.ErrInvalid)
	}
	found, err := s.accounts.FindByIDs(ctx, []string{u.String()})
	if err != nil {
		return "", err
	}
	if len(found) == 0 {
		return "", fmt.Errorf("%w: parent account does not exist", domain.ErrInvalid)
	}
	if len(found) != 1 {
		return "", fmt.Errorf("%w: expected one parent account, got %d", domain.ErrInvalid, len(found))
	}
	parent := found[0]

	n, err := s.accounts.CountChildren(ctx, parent.ID())
	if err != nil {
		return "", err
	}
	code := fmt.Sprintf("%s-%02d", parent.Code(), n+1)

	account, err := domain.NewSubAccount(uuid.NewString(), code, name, parent)
	if err != nil {
		return "", err
	}
	if err := s.accounts.Add(ctx, account); err != nil {
		return "", err
	}
	return account.ID(), nil
}
