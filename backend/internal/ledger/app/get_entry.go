package app

import (
	"context"
	"time"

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
}

func (s *EntryService) Get(ctx context.Context, id string) (*EntryView, error) {
	return s.reader.GetByID(ctx, id)
}
