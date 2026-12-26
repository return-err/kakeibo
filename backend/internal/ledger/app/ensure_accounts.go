package app

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/return-err/kakeibo/internal/ledger/domain"
)

func (s *EntryService) ensureAccountsExist(ctx context.Context, entry *domain.JournalEntry) error {
	seen := make(map[string]bool)
	var ids []string
	for _, l := range entry.Lines() {
		u, err := uuid.Parse(l.AccountID())
		if err != nil {
			return fmt.Errorf("%w: account_id %q is not a valid id", domain.ErrInvalid, l.AccountID())
		}
		id := u.String()
		if !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}

	found, err := s.accounts.FindByIDs(ctx, ids)
	if err != nil {
		return err
	}
	exists := make(map[string]bool, len(found))
	for _, a := range found {
		exists[a.ID()] = true
	}
	for _, id := range ids {
		if !exists[id] {
			return fmt.Errorf("%w: account %s does not exist", domain.ErrInvalid, id)
		}
	}

	parents, err := s.accounts.FindParentIDs(ctx, ids)
	if err != nil {
		return err
	}
	if len(parents) > 0 {
		return fmt.Errorf("%w: account %s has sub-accounts, choose one of them", domain.ErrInvalid, parents[0])
	}

	return nil
}
