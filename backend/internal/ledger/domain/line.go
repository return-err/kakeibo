package domain

import (
	"errors"
	"fmt"

	"github.com/shopspring/decimal"
)

var ErrInvalid = errors.New("invalid")

type Side int

const (
	Debit Side = iota + 1
	Credit
)

type Line struct {
	accountID string
	side      Side
	amount    decimal.Decimal
}

func NewLine(accountID string, side Side, amount decimal.Decimal) (Line, error) {
	if accountID == "" {
		return Line{}, fmt.Errorf("%w: account is required", ErrInvalid)
	}
	if side != Debit && side != Credit {
		return Line{}, fmt.Errorf("%w: side must be debit or credit", ErrInvalid)
	}
	if !amount.IsPositive() {
		return Line{}, fmt.Errorf("%w: amount must be positive", ErrInvalid)
	}
	if !amount.Equal(amount.Truncate(0)) {
		return Line{}, fmt.Errorf("%w: amount must be an integer for JPY", ErrInvalid)
	}
	return Line{
		accountID: accountID,
		side:      side,
		amount:    amount,
	}, nil
}

func (l Line) AccountID() string       { return l.accountID }
func (l Line) Side() Side              { return l.side }
func (l Line) Amount() decimal.Decimal { return l.amount }
