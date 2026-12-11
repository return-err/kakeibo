package model

type Expense struct {
	ID       int64  `json:"id"`
	Amount   int64  `json:"amount"`
	Category string `json:"category"`
	Date     string `json:"date"`
}

type Category struct {
	Name   string
	Amount int64
}

type Summary struct {
	Month      string     `json:"month"`
	Total      int64      `json:"total"`
	Categories []Category `json:"categories"`
}
