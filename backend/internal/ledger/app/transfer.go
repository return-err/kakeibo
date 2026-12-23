package app

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/return-err/kakeibo/internal/ledger/domain"
	"github.com/shopspring/decimal"
)

type TransferCommand struct {
	Date          time.Time
	Description   string
	FromAccountID string
	ToAccountID   string
	Amount        decimal.Decimal
}

func (s *EntryService) Transfer(ctx context.Context, cmd TransferCommand) (string, error) {
	entry, err := domain.NewTransfer(uuid.NewString(), cmd.Date, cmd.Description, cmd.FromAccountID, cmd.ToAccountID, cmd.Amount)
	if err != nil {
		return "", err
	}
	return s.postAndSave(ctx, entry)
}
