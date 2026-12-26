package app

import (
	"context"
	"time"
)

type AccountView struct {
	ID         string
	ParentID   string
	Code       string
	Name       string
	Type       string
	Selectable bool
}

func (s *EntryService) ListMonth(ctx context.Context, year int, month time.Month) ([]EntryView, error) {
	from := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	return s.reader.ListByDateRange(ctx, from, from.AddDate(0, 1, 0))
}

func (s *EntryService) ListAccounts(ctx context.Context) ([]AccountView, error) {
	return s.reader.ListAccounts(ctx)
}
