package app

import (
	"context"

	"github.com/return-err/kakeibo/internal/ledger/domain"
)

func (f *fakeAccounts) FindParentIDs(ctx context.Context, ids []string) ([]string, error)
func (f *fakeAccounts) CountChildren(_ context.Context, parentID string) (int, error)
func (f *fakeAccounts) Add(_ context.Context, a *domain.Account) error
