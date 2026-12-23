package domain

import (
	"errors"
	"testing"
	"time"

	"github.com/shopspring/decimal"
)

func mustLine(t *testing.T, account string, side Side, amount string) Line {
	t.Helper()
	l, err := NewLine(account, side, decimal.RequireFromString(amount))
	if err != nil {
		t.Fatal(err)
	}
	return l
}

var testDate = time.Now()

func TestNewJournalEntry(t *testing.T) {
	tests := []struct {
		name    string
		desc    string
		lines   []Line
		wantErr bool
	}{
		{"balanced", "grocery stroe", []Line{mustLine(t, "food", Debit, "500"), mustLine(t, "cash", Credit, "500")}, false},
		{"balanced with 3 lines", "grocery stroe", []Line{mustLine(t, "food", Debit, "500"), mustLine(t, "daily", Debit, "200"), mustLine(t, "cash", Credit, "700")}, false},
		{"unbalanced", "grocery stroe", []Line{mustLine(t, "food", Debit, "5200"), mustLine(t, "cash", Credit, "500")}, true},
		{"one line only", "grocery stroe", []Line{mustLine(t, "food", Debit, "500")}, true},
		{"blank description", " ", []Line{mustLine(t, "food", Debit, "500"), mustLine(t, "cash", Credit, "500")}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewJournalEntry("e1", testDate, tt.desc, tt.lines)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr = %v", err, tt.wantErr)
			}
			if err != nil && !errors.Is(err, ErrInvalid) {
				t.Fatalf("want ErrInvalid, got %v", err)
			}
		})
	}
}

func TestLinesAreProtected(t *testing.T) {
	in := []Line{mustLine(t, "food", Debit, "500"), mustLine(t, "cash", Credit, "500")}
	e, err := NewJournalEntry("e1", testDate, "grocery store", in)
	if err != nil {
		t.Fatal(err)
	}

	in[0] = mustLine(t, "food", Debit, "65486")
	out := e.Lines()
	out[0] = mustLine(t, "food", Debit, "57")

	got := e.Lines()[0].Amount()
	if !got.Equal(decimal.NewFromInt(500)) {
		t.Fatalf("entry was modified from outside: %s", got)
	}
}

func TestPost(t *testing.T) {
	e, err := NewJournalEntry("e1", testDate, "grocery store", []Line{mustLine(t, "food", Debit, "500"), mustLine(t, "cash", Credit, "500")})
	if err != nil {
		t.Fatal(err)
	}
	if e.Status() != StatusDraft {
		t.Fatalf("status = %s", e.Status())
	}

	if err := e.Post(); err != nil {
		t.Fatalf("first post should succeed, got %v", err)
	}

	if e.Status() != StatusPosted {
		t.Fatalf("status = %s, want %s", e.Status(), StatusPosted)
	}

	if err := e.Post(); !errors.Is(err, ErrInvalid) {
		t.Fatalf("posting twice should fail with ErrInvalid, got %v", err)
	}
}
