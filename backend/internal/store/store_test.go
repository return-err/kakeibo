package store

import (
	"database/sql"
	"testing"

	"github.com/go-playground/assert/v2"
	"github.com/return-err/kakeibo/internal/model"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

func TestSummary(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := createSqlite(db); err != nil {
		t.Fatal(err)
	}
	s := NewStore(db)

	s.Add(&model.Expense{Amount: 500, Category: "食費", Date: "2026-12-01"})
	s.Add(&model.Expense{Amount: 300, Category: "食費", Date: "2026-12-31"})
	s.Add(&model.Expense{Amount: 1000, Category: "交通", Date: "2026-11-30"})
	s.Add(&model.Expense{Amount: 700, Category: "交通", Date: "2027-01-01"})

	got, err := s.Summary("2026-12")
	require.NoError(t, err)
	assert.Equal(t, 1, len(got))
	assert.Equal(t, int64(800), got[0].Amount)
}
