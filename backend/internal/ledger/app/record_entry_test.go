package app

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/return-err/kakeibo/internal/ledger/domain"
	"github.com/shopspring/decimal"
)

const (
	foodID    = "aaaaaaaa-1111-1111-1111-111111111111"
	cashID    = "bbbbbbbb-2222-2222-2222-222222222222"
	missingID = "99999999-9999-9999-9999-999999999999"
)

type fakeRepo struct {
	saved []*domain.JournalEntry
}

type fakeAccounts struct {
	known map[string]*domain.Account
}

func (f *fakeRepo) Save(_ context.Context, e *domain.JournalEntry) error {
	f.saved = append(f.saved, e)
	return nil
}

func (f *fakeRepo) Find(_ context.Context, _ string) (*domain.JournalEntry, error) {
	return nil, domain.ErrNotFound
}

func newFakeAccounts(t *testing.T) *fakeAccounts {
	t.Helper()
	food, err := domain.NewAccount(foodID, "5010", "食費", domain.Expense)
	if err != nil {
		t.Fatal(err)
	}
	cash, err := domain.NewAccount(cashID, "1010", "現金", domain.Asset)
	if err != nil {
		t.Fatal(err)
	}
	return &fakeAccounts{known: map[string]*domain.Account{foodID: food, cashID: cash}}
}

func (f *fakeAccounts) FindByIDs(_ context.Context, ids []string) ([]*domain.Account, error) {
	var out []*domain.Account
	for _, id := range ids {
		if a, ok := f.known[id]; ok {
			out = append(out, a)
		}
	}
	return out, nil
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
				{AccountID: foodID, Debit: dec("500")},
				{AccountID: cashID, Credit: dec("500")},
			},
			wantErr:   false,
			wantSaved: 1,
		},
		{
			name: "uppercase account id is accepted",
			lines: []LineInput{
				{AccountID: strings.ToUpper(foodID), Debit: dec("500")},
				{AccountID: cashID, Credit: dec("500")},
			},
			wantErr:   false,
			wantSaved: 1,
		},
		{
			name: "unbalanced",
			lines: []LineInput{
				{AccountID: foodID, Debit: dec("500")},
				{AccountID: cashID, Credit: dec("200")},
			},
			wantErr: true,
		},
		{
			name: "both debit and credit on one line",
			lines: []LineInput{
				{AccountID: foodID, Debit: dec("500"), Credit: dec("500")},
				{AccountID: cashID, Credit: dec("1000")},
			},
			wantErr: true,
		},
		{
			name: "neither debit nor credit",
			lines: []LineInput{
				{AccountID: foodID},
				{AccountID: cashID, Credit: dec("200")},
			},
			wantErr: true,
		},
		{
			name: "account does not exist",
			lines: []LineInput{
				{AccountID: foodID, Debit: dec("200")},
				{AccountID: missingID, Credit: dec("200")},
			},
			wantErr: true,
		},
		{
			name: "account id is not a uuid",
			lines: []LineInput{
				{AccountID: foodID, Debit: dec("200")},
				{AccountID: "cash", Credit: dec("200")},
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeRepo{}
			svc := NewEntryService(repo, newFakeAccounts(t), nil)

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

func TestRecord_SameAccountOnMultipleLines(t *testing.T) {
	repo := &fakeRepo{}
	svc := NewEntryService(repo, newFakeAccounts(t), nil)

	_, err := svc.Record(context.Background(), RecordEntryCommand{
		Date:        time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC),
		Description: "まとめ買い",
		Lines: []LineInput{
			{AccountID: foodID, Debit: dec("300")},
			{AccountID: foodID, Debit: dec("200")},
			{AccountID: cashID, Credit: dec("500")},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(repo.saved) != 1 {
		t.Fatalf("saved %d entries, want 1", len(repo.saved))
	}
}
