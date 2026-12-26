package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/return-err/kakeibo/internal/ledger/domain"
)

func (f *fakeAccounts) FindParentIDs(ctx context.Context, ids []string) ([]string, error) {
	var out []string
	for _, id := range ids {
		if n, _ := f.CountChildren(ctx, id); n > 0 {
			out = append(out, id)
		}
	}
	return out, nil
}

func (f *fakeAccounts) CountChildren(_ context.Context, parentID string) (int, error) {
	n := 0
	for _, a := range f.known {
		if a.ParentID() == parentID {
			n++
		}
	}
	return n, nil
}

func (f *fakeAccounts) Add(_ context.Context, a *domain.Account) error {
	f.known[a.ID()] = a
	return nil
}

func TestAddSubAccount(t *testing.T) {
	ctx := context.Background()
	accouts := newFakeAccounts(t)
	svc := NewEntryService(&fakeRepo{}, accouts, nil)

	id, err := svc.AddSubAccount(ctx, cashID, "お財布")
	if err != nil {
		t.Fatal(err)
	}
	if got := accouts.known[id].Code(); got != "1010-01" {
		t.Fatalf("code = %s", got)
	}

	record := func(from string) error {
		_, err := svc.Transfer(ctx, TransferCommand{Date: time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC), Description: "grocery store", FromAccountID: from, ToAccountID: foodID, Amount: dec("500")})
		return err
	}

	if err := record(cashID); !errors.Is(err, domain.ErrInvalid) {
		t.Fatalf("parent: want ErrInvalid, gpt %v", err)
	}
	if err := record(id); err != nil {
		t.Fatal(err)
	}
}
