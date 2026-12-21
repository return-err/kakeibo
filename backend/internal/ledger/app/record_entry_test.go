package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/return-err/kakeibo/internal/ledger/domain"
	"github.com/shopspring/decimal"
)

type fakeRepo struct {
	saved []*domain.JournalEntry
}

func (f *fakeRepo) Save(_ context.Context, e *domain.JournalEntry) error {
	f.saved = append(f.saved, e)
	return nil
}

func (f *fakeRepo) Find(_ context.Context, _ string) (*domain.JournalEntry, error) {
	return nil, domain.ErrNotFound
}

func dec(s string) decimal.Decimal {
	return decimal.RequireFromString(s)
}

func TestRecoed(t *testing.T) {
	date := time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name      string
		lines     []LineInput
		wantErr   bool
		wantSaved int
	}{
		{
			name: "balanced",
			lines: []LineInput{
				{AccountID: "food", Debit: dec("500")},
				{AccountID: "cash", Credit: dec("500")},
			},
			wantErr:   false,
			wantSaved: 1,
		},
		{
			name: "unbalanced",
			lines: []LineInput{
				{AccountID: "food", Debit: dec("500")},
				{AccountID: "cash", Credit: dec("200")},
			},
			wantErr: true,
		},
		{
			name: "both debit and credit on one line",
			lines: []LineInput{
				{AccountID: "food", Debit: dec("500"), Credit: dec("500")},
				{AccountID: "cash", Credit: dec("1000")},
			},
			wantErr: true,
		},
		{
			name: "neither debit nor credit",
			lines: []LineInput{
				{AccountID: "food"},
				{AccountID: "cash", Credit: dec("200")},
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeRepo{}
			svc := NewEntryService(repo, nil, nil)

			id, err := svc.Record(context.Background(), RecordEntryCommand{Date: date, Description: "grocery store", Lines: tt.lines})
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr = %v", err, tt.wantErr)
			}
			if err != nil && !errors.Is(err, domain.ErrInvalid) {
				t.Fatalf("want ErrInvalid, got %v", err)
			}
			if len(repo.saved) != tt.wantSaved {
				t.Fatalf("saved %d entries, want %d", len(repo.saved), tt.wantSaved)
			}
			if err == nil && id == "" {
				t.Fatal("id should not be empty")
			}
		})
	}
}
