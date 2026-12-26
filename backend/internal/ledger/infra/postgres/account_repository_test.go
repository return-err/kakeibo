package postgres

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"testing"

	"github.com/return-err/kakeibo/internal/ledger/domain"
)

func TestAccountRepository_FindByIDs(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()

	var cashID string
	if err := db.QueryRowContext(ctx, `SELECT id FROM accounts WHERE code = '1010'`).Scan(&cashID); err != nil {
		t.Fatal("account 1010 not found (run the app once to seed):", err)
	}

	repo := NewAccountRepository(db)

	got, err := repo.FindByIDs(ctx, []string{cashID, "00000000-0000-0000-0000-000000000000"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d accounts, want 1", len(got))
	}
	if got[0].Code() != "1010" || got[0].Type() != domain.Asset || got[0].NormalBalance() != domain.Debit {
		t.Fatalf("unexpected account: %s %s", got[0].Code(), got[0].Type())
	}

	none, err := repo.FindByIDs(ctx, nil)
	if err != nil || len(none) != 0 {
		t.Fatalf("empty input: %v, %d", err, len(none))
	}
}

func TestAccountRepository_SubAccount(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	ctx := context.Background()
	repo := NewAccountRepository(db)

	var parentID, childID string
	if err := db.QueryRowContext(ctx, `SELECT id FROM accounts WHERE code = '1020'`).Scan(&parentID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(ctx, `SELECT gen_random_uuid()`).Scan(&childID); err != nil {
		t.Fatal(err)
	}

	found, err := repo.FindByIDs(ctx, []string{parentID})
	if err != nil {
		t.Fatal(err)
	}
	child, err := domain.NewSubAccount(childID, "TEST-01", "テスト", found[0])
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.ExecContext(ctx, `DELETE FROM accounts WHERE id = $1`, childID)
	})

	if err := repo.Add(ctx, child); err != nil {
		t.Fatal(err)
	}
	got, err := repo.FindByIDs(ctx, []string{childID})
	if err != nil || len(got) != 1 || got[0].ParentID() != parentID {
		t.Fatalf("child not restored: %v", err)
	}
	parents, err := repo.FindParentIDs(ctx, []string{parentID, childID})
	if err != nil || len(parents) != 1 || parents[0] != parentID {
		t.Fatalf("parents = %v, %v", parents, err)
	}
	if err := repo.Add(ctx, child); !errors.Is(err, domain.ErrInvalid) {
		t.Fatalf("duplicate: want ErrInvalid, got %v", err)
	}
}
