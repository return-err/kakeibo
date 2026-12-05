package store

import (
	"database/sql"
	"fmt"

	"github.com/return-err/kakeibo/internal/apperror"
)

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

func (s *Store) Delete(id int64) error {
	deleteSQL := "DELETE FROM expenses WHERE id = ?"
	res, err := s.db.Exec(deleteSQL, id)
	if err != nil {
		return fmt.Errorf("failed to execute delete expense %d: %w", id, err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check rows affected on delete expense %d: %w", id, err)
	}
	if rows == 0 {
		return apperror.ErrExpenseNotFound
	}

	return nil
}
