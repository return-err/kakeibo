package service

import (
	"context"
	"strings"
	"time"

	"github.com/return-err/kakeibo/internal/apperror"
	"github.com/return-err/kakeibo/internal/model"
	"github.com/return-err/kakeibo/internal/store"
	"github.com/shopspring/decimal"
)

type JournalService struct {
	store *store.Store
}

func NewJournalService(store *store.Store) *JournalService {
	return &JournalService{store: store}
}

func (s *JournalService) Create(ctx context.Context, req *model.CreateEntryReq) (string, error) {
	date, err := time.Parse("2006-01-02", req.TransactionDate)
	if err != nil {
		return "", apperror.Invalid("transaction_date must be YYYY-MM-DD")
	}
	if strings.TrimSpace(req.Description) == "" {
		return "", apperror.Invalid("empty description")
	}
	if len(req.Lines) < 2 {
		return "", apperror.Invalid("at least 2 lines are required")
	}

	totalDebit, totalCredit := decimal.Zero, decimal.Zero
	for i, l := range req.Lines {
		if l.AccountID == "" {
			return "", apperror.Invalid("lines %d: account_id is required", i+1)
		}
		hasDebit := l.Debit.IsPositive()
		hasCredit := l.Credit.IsPositive()
		if hasDebit == hasCredit {
			return "", apperror.Invalid("lines %d: exactly one of debit or credit must be greater than 0", i+1)
		}
		totalDebit = totalDebit.Add(l.Debit)
		totalCredit = totalCredit.Add(l.Credit)
	}

	if !totalDebit.Equal(totalCredit) {
		return "", apperror.Invalid("debit %s != credit %s", totalDebit, totalCredit)
	}

	entryID, err := s.store.Create(ctx, req, date)
	if err != nil {
		return "", err
	}

	return entryID, nil
}

func (s *JournalService) GetByID(ctx context.Context, id string) (*model.EntryResp, error) {
	return s.store.GetByID(ctx, id)
}
