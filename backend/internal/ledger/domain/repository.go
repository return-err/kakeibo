package domain

import (
	"context"
	"errors"
)

var ErrNotFound = errors.New("not found")

type EntryRepository interface {
	Save(ctx context.Context, e *JournalEntry) error
	Find(ctx context.Context, id string) (*JournalEntry, error)
}

type AccountRepository interface {
	FindByIDs(ctx context.Context, ids []string) ([]*Account, error)
	FindParentIDs(ctx context.Context, ids []string) ([]string, error)
	CountChildren(ctx context.Context, parentID string) (int, error)
	Add(ctx context.Context, a *Account) error
}
