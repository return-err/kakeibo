package domain

import (
	"errors"
	"testing"
)

func TestNewAccount(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		code    string
		accName string
		typ     AccountType
		wantErr bool
	}{
		{"ok", "a1", "1010", "現金", Asset, false},
		{"no id", "", "1010", "現金", Asset, true},
		{"blank code", "a1", " ", "現金", Asset, true},
		{"blank name", "a1", "1010", " ", Asset, true},
		{"unknown type", "a1", "1010", "現金", AccountType("OTHER"), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewAccount(tt.id, tt.code, tt.accName, tt.typ)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr = %v", err, tt.wantErr)
			}
			if err != nil && !errors.Is(err, ErrInvalid) {
				t.Fatalf("want ErrInvalid, got %v", err)
			}
		})
	}
}

func TestNormalBalance(t *testing.T) {
	tests := []struct {
		typ  AccountType
		want Side
	}{
		{Asset, Debit},
		{Expense, Debit},
		{Liability, Credit},
		{Equity, Credit},
		{Revenue, Credit},
	}
	for _, tt := range tests {
		if got := tt.typ.NormalBalance(); got != tt.want {
			t.Errorf("%s: got %v, want %v", tt.typ, got, tt.want)
		}
	}
}
