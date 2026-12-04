package main

import "database/sql"

type Expense struct {
	ID     int64  `json:"id"`
	Amount int64  `json:"amount"`
	Date   string `json:"date"`
}

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) Init() error {
	initSQL := `
	CREATE TABLE IF NOT EXISTS expenses (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		amount INTEGER NOT NULL,
		date TEXT NOT NULL
	)
	`
	_, err := s.db.Exec(initSQL)
	return err
}

func (s *Store) Add(e *Expense) error {
	addSQL := `
	INSERT INTO expenses (amount, date)
	VALUES (?, ?)
	`
	res, err := s.db.Exec(addSQL, e.Amount, e.Date)
	if err != nil {
		return err
	}
	e.ID, err = res.LastInsertId()
	return err
}

func (s *Store) List() ([]Expense, error) {
	rows, err := s.db.Query(`
		SELECT id, amount, date
		FROM expenses
		ORDER BY date DESC, id DESC
		`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []Expense{}
	for rows.Next() {
		var e Expense
		err := rows.Scan(&e.ID, &e.Amount, &e.Date)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
