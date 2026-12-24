package app

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/return-err/kakeibo/internal/ledger/domain"
)

type accountSeed struct {
	code string
	name string
	typ  domain.AccountType
}

var commonSeeds = []accountSeed{
	{"1010", "現金", domain.Asset},
	{"1020", "普通預金", domain.Asset},
	{"2010", "クレジットカード未払", domain.Liability},
	{"3010", "元入金", domain.Equity},
	{"4010", "給料", domain.Revenue},
	{"5030", "旅費交通費", domain.Expense},
	{"5040", "水道光熱費", domain.Expense},
	{"5050", "通信費", domain.Expense},
	{"5060", "家賃", domain.Expense},
	{"5070", "娯楽費", domain.Expense},
	{"5080", "医療費", domain.Expense},
	{"5090", "雑費", domain.Expense},
}

var presets = map[string][]accountSeed{
	"simple": {
		{"5010", "食費・日用品費", domain.Expense},
	},
	"detailed": {
		{"5010", "食費", domain.Expense},
		{"5020", "日用品費", domain.Expense},
	},
}

type AccountInitializer interface {
	CreateIfEmpty(ctx context.Context, accounts []*domain.Account) error
}

func InitAccounts(ctx context.Context, store AccountInitializer, preset string) error {
	extra, ok := presets[preset]
	if !ok {
		return fmt.Errorf("%w: unknown account preset %q", domain.ErrInvalid, preset)
	}

	seeds := append([]accountSeed{}, commonSeeds...)
	seeds = append(seeds, extra...)
	accounts := make([]*domain.Account, 0, len(seeds))
	for _, s := range seeds {
		a, err := domain.NewAccount(uuid.NewString(), s.code, s.name, s.typ)
		if err != nil {
			return err
		}
		accounts = append(accounts, a)
	}

	return store.CreateIfEmpty(ctx, accounts)
}
