package domain

import (
	"errors"
	"testing"

	"github.com/shopspring/decimal"
)

func TestNewLine(t *testing.T) {
	ten := decimal.NewFromInt(10)

	tests := []struct {
		name    string
		account string
		side    Side
		amount  decimal.Decimal
		wantErr bool
	}{
		{
			name:    "ok debit",
			account: "cash",
			side:    Debit,
			amount:  ten,
			wantErr: false,
		},
		{
			name:    "ok credit",
			account: "cash",
			side:    Credit,
			amount:  ten,
			wantErr: false,
		},
		{
			name:    "no account",
			account: "",
			side:    Debit,
			amount:  ten,
			wantErr: true,
		},
		{
			name:    "bad side",
			account: "cash",
			side:    Side(0),
			amount:  ten,
			wantErr: true,
		},
		{
			name:    "zero amount",
			account: "cash",
			side:    Debit,
			amount:  decimal.Zero,
			wantErr: true,
		},
		{
			name:    "negative amount",
			account: "cash",
			side:    Debit,
			amount:  ten.Neg(),
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewLine(tt.account, tt.side, tt.amount)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr = %v", err, tt.wantErr)
			}
			if err != nil && !errors.Is(err, ErrInvalid) {
				t.Fatalf("want ErrInvalid, got %v", err)
			}
		})
	}
}
