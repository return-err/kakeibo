package model

import "github.com/shopspring/decimal"

type CreateLineReq struct {
	AccountID string          `json:"account_id"`
	Debit     decimal.Decimal `json:"debit"`
	Credit    decimal.Decimal `json:"credit"`
}

type CreateEntryReq struct {
	TransactionDate string          `json:"transaction_date"`
	Description     string          `json:"description"`
	Lines           []CreateLineReq `json:"lines"`
}
