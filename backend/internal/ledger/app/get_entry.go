package app

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/return-err/kakeibo/internal/ledger/domain"
	"github.com/shopspring/decimal"
)

type EntryView struct {
	ID          string
	Date        time.Time
	Description string
	Status      string
	Lines       []LineView
}

type LineView struct {
	AccountID   string
	AccountName string
	Debit       decimal.Decimal
	Credit      decimal.Decimal
}

type EntryReader interface {
	GetByID(ctx context.Context, id string) (*EntryView, error)
	ListByDateRange(ctx context.Context, from, to time.Time) ([]EntryView, error)
	ListAccounts(ctx context.Context) ([]AccountView, error)
}

func (s *EntryService) Get(ctx context.Context, id string) (*EntryView, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, domain.ErrNotFound
	}
	return s.reader.GetByID(ctx, id)
}
