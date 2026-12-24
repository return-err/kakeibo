package postgres

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/return-err/kakeibo/internal/ledger/domain"
	"github.com/shopspring/decimal"
)

func TestEntryRepository_SaveAndFind(t *testing.T) {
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

	var cashID, foodID, entryID string
	if err := db.QueryRowContext(ctx, `SELECT id FROM accounts WHERE code = '1010'`).Scan(&cashID); err != nil {
		t.Fatal("account 1010 not found (run the app once to seed):", err)
	}
	if err := db.QueryRowContext(ctx, `SELECT id FROM accounts WHERE code = '5010'`).Scan(&foodID); err != nil {
		t.Fatal("account 5010 not found:", err)
	}
	if err := db.QueryRowContext(ctx, `SELECT gen_random_uuid()`).Scan(&entryID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.ExecContext(ctx, `DELETE FROM journal_entries WHERE id = $1`, entryID)
	})

	debit, err := domain.NewLine(foodID, domain.Debit, decimal.NewFromInt(500))
	if err != nil {
		t.Fatal(err)
	}
	credit, err := domain.NewLine(cashID, domain.Credit, decimal.NewFromInt(500))
	if err != nil {
		t.Fatal(err)
	}
	entry, err := domain.NewJournalEntry(entryID, time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC), "grocery store", []domain.Line{debit, credit})
	if err != nil {
		t.Fatal(err)
	}

	repo := NewEntryRepository(db)

	if err := repo.Save(ctx, entry); err != nil {
		t.Fatal(err)
	}
	got, err := repo.Find(ctx, entryID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Description() != "grocery store" || got.Status() != domain.StatusDraft || len(got.Lines()) != 2 {
		t.Fatalf("unexpected entry: %q %s %d lines", got.Description(), got.Status(), len(got.Lines()))
	}

	if err := got.Post(); err != nil {
		t.Fatal(err)
	}
	if err := repo.Save(ctx, got); err != nil {
		t.Fatal(err)
	}
	again, err := repo.Find(ctx, entryID)
	if err != nil {
		t.Fatal(err)
	}
	if again.Status() != domain.StatusPosted || len(again.Lines()) != 2 {
		t.Fatalf("after update: %s, %d", again.Status(), len(again.Lines()))
	}

	_, err = repo.Find(ctx, "00000000-0000-0000-0000-000000000000")
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}
