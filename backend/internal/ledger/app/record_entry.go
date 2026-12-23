package app

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/return-err/kakeibo/internal/ledger/domain"
	"github.com/shopspring/decimal"
)

type RecordEntryCommand struct {
	Date        time.Time
	Description string
	Lines       []LineInput
}

type LineInput struct {
	AccountID string
	Debit     decimal.Decimal
	Credit    decimal.Decimal
}

func (in LineInput) toLine() (domain.Line, error) {
	hasDebit := in.Debit.IsPositive()
	hasCredit := in.Credit.IsPositive()
	if hasDebit == hasCredit {
		return domain.Line{}, fmt.Errorf("%w: exactly one of debit or credit must be greater than 0", domain.ErrInvalid)
	}
	if hasDebit {
		return domain.NewLine(in.AccountID, domain.Debit, in.Debit)
	}
	return domain.NewLine(in.AccountID, domain.Credit, in.Credit)
}

type EntryService struct {
	repo     domain.EntryRepository
	accounts domain.AccountRepository
	reader   EntryReader
}

func NewEntryService(repo domain.EntryRepository, accounts domain.AccountRepository, reader EntryReader) *EntryService {
	return &EntryService{repo: repo, accounts: accounts, reader: reader}
}

func (s *EntryService) Record(ctx context.Context, cmd RecordEntryCommand) (string, error) {
	lines := make([]domain.Line, 0, len(cmd.Lines))
	for i, in := range cmd.Lines {
		line, err := in.toLine()
		if err != nil {
			return "", fmt.Errorf("line %d: %w", i+1, err)
		}
		lines = append(lines, line)
	}

	entry, err := domain.NewJournalEntry(uuid.NewString(), cmd.Date, cmd.Description, lines)
	if err != nil {
		return "", err
	}

	return s.postAndSave(ctx, entry)
}

func (s *EntryService) postAndSave(ctx context.Context, entry *domain.JournalEntry) (string, error) {
	if err := s.ensureAccountsExist(ctx, entry); err != nil {
		return "", err
	}
	if err := entry.Post(); err != nil {
		return "", err
	}
	if err := s.repo.Save(ctx, entry); err != nil {
		return "", err
	}
	return entry.ID(), nil
}
