package postgres

import (
	"context"
	"database/sql"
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
