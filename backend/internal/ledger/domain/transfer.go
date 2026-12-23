package domain

import (
	"fmt"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

func NewTransfer(id string, date time.Time, description, fromAccountID, toAccountID string, amount decimal.Decimal) (*JournalEntry, error) {
	if strings.EqualFold(fromAccountID, toAccountID) {
		return nil, fmt.Errorf("%w: from and to must be different accounts", ErrInvalid)
	}
	to, err := NewLine(toAccountID, Debit, amount)
	if err != nil {
		return nil, err
	}
	from, err := NewLine(fromAccountID, Credit, amount)
	if err != nil {
		return nil, err
	}
	return NewJournalEntry(id, date, description, []Line{to, from})
}
