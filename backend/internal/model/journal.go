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

type LineResp struct {
	AccountID   string          `json:"account_id"`
	AccountName string          `json:"account_name"`
	Debit       decimal.Decimal `json:"debit"`
	Credit      decimal.Decimal `json:"credit"`
}

type EntryResp struct {
	ID              string     `json:"id"`
	TransactionDate string     `json:"transaction_date"`
	Description     string     `json:"description"`
	Status          string     `json:"status"`
	Lines           []LineResp `json:"lines"`
}
