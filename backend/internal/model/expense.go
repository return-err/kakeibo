package model

type Expense struct {
	ID       int64  `json:"id"`
	Amount   int64  `json:"amount"`
	Category string `json:"category"`
	Date     string `json:"date"`
}

type Category struct {
	Category string `json:"category"`
	Total    int64  `json:"total"`
}

type Summary struct {
	Month      string     `json:"month"`
	Total      int64      `json:"total"`
	ByCategory []Category `json:"by_category"`
}
