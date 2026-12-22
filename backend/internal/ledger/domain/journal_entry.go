package domain

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

type EntryStatus string

const (
	StatusDraft  EntryStatus = "DRAFT"
	StatusPosted EntryStatus = "POSTED"
	StatusVoid   EntryStatus = "VOID"
)

type JournalEntry struct {
	id          string
	date        time.Time
	description string
	status      EntryStatus
	lines       []Line
}

func NewJournalEntry(id string, date time.Time, description string, lines []Line) (*JournalEntry, error) {
	description = strings.TrimSpace(description)
	if description == "" {
		return nil, fmt.Errorf("%w: description is required", ErrInvalid)
	}
	if len(lines) < 2 {
		return nil, fmt.Errorf("%w: at least 2 lines are required", ErrInvalid)
	}

	debit, credit := decimal.Zero, decimal.Zero
	for _, l := range lines {
		if l.side == Debit {
			debit = debit.Add(l.amount)
		} else {
			credit = credit.Add(l.amount)
		}
	}
	if !debit.Equal(credit) {
		return nil, fmt.Errorf("%w: debit %s != credit %s", ErrInvalid, debit, credit)
	}

	return &JournalEntry{
		id:          id,
		date:        date,
		description: description,
		status:      StatusPosted,
		lines:       slices.Clone(lines),
	}, nil
}

func RestoreJournalEntry(id string, date time.Time, description string, status EntryStatus, lines []Line) (*JournalEntry, error) {
	e, err := NewJournalEntry(id, date, description, lines)
	if err != nil {
		return nil, err
	}
	e.status = status
	return e, nil
}

func (e *JournalEntry) Post() error {
	if e.status != StatusDraft {
		return fmt.Errorf("%w: only a draft entry can be posted (now %s)", ErrInvalid, e.status)
	}
	e.status = StatusPosted
	return nil
}

func (e *JournalEntry) Void() error {
	if e.status == StatusVoid {
		return fmt.Errorf("%w: entry is already void", ErrInvalid)
	}
	e.status = StatusVoid
	return nil
}

func (e *JournalEntry) ID() string          { return e.id }
func (e *JournalEntry) Date() time.Time     { return e.date }
func (e *JournalEntry) Description() string { return e.description }
func (e *JournalEntry) Status() EntryStatus { return e.status }
func (e *JournalEntry) Lines() []Line       { return slices.Clone(e.lines) }
