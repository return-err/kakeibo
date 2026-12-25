package domain

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

type AccountType string

const (
	Asset     AccountType = "ASSET"
	Liability AccountType = "LIABILITY"
	Equity    AccountType = "EQUITY"
	Revenue   AccountType = "REVENUE"
	Expense   AccountType = "EXPENSE"
)

func (t AccountType) valid() bool {
	switch t {
	case Asset, Liability, Equity, Revenue, Expense:
		return true
	default:
		return false
	}
}

func (t AccountType) NormalBalance() Side {
	switch t {
	case Asset, Expense:
		return Debit
	default:
		return Credit
	}
}

type Account struct {
	id          string
	code        string
	name        string
	accountType AccountType
	parentID    string
}

func NewAccount(id, code, name string, accountType AccountType) (*Account, error) {
	if id == "" {
		return nil, fmt.Errorf("%w: account id is required", ErrInvalid)
	}
	code = strings.TrimSpace(code)
	if code == "" {
		return nil, fmt.Errorf("%w: account code is required", ErrInvalid)
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("%w: account name is required", ErrInvalid)
	}
	if utf8.RuneCountInString(name) > 100 {
		return nil, fmt.Errorf("%w: account name is too long", ErrInvalid)
	}
	if !accountType.valid() {
		return nil, fmt.Errorf("%w: unknown account type %q", ErrInvalid, accountType)
	}
	return &Account{id: id, code: code, name: name, accountType: accountType}, nil
}

func NewSubAccount(id, code, name string, parent *Account) (*Account, error) {
	if parent.parentID != "" {
		return nil, fmt.Errorf("%w: only one level of sub-accounts is allowed", ErrInvalid)
	}
	a, err := NewAccount(id, code, name, parent.accountType)
	if err != nil {
		return nil, err
	}
	a.parentID = parent.id
	return a, nil
}

func RestoreAccount(id, code, name string, accountType AccountType, parentID string) (*Account, error) {
	a, err := NewAccount(id, code, name, accountType)
	if err != nil {
		return nil, err
	}
	a.parentID = parentID
	return a, nil
}

func (a *Account) ID() string          { return a.id }
func (a *Account) ParentID() string    { return a.parentID }
func (a *Account) Code() string        { return a.code }
func (a *Account) Name() string        { return a.name }
func (a *Account) Type() AccountType   { return a.accountType }
func (a *Account) NormalBalance() Side { return a.accountType.NormalBalance() }
