package app

import (
	"context"

	"github.com/google/uuid"
	"github.com/return-err/kakeibo/internal/ledger/domain"
)

func (s *EntryService) Void(ctx context.Context, id string) error {
	if _, err := uuid.Parse(id); err != nil {
		return domain.ErrNotFound
	}
	entry, err := s.repo.Find(ctx, id)
	if err != nil {
		return err
	}
	if err := entry.Void(); err != nil {
		return err
	}
	return s.repo.Save(ctx, entry)
}
