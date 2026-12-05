package store

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/return-err/kakeibo/internal/apperror"
)

type Expense struct {
	ID       int64  `json:"id"`
	Amount   int64  `json:"amount"`
	Category string `json:"category"`
	Date     string `json:"date"`
}

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) Add(e *Expense) error {
	addSQL := `
	INSERT INTO expenses (amount, category, date)
	VALUES (?, ?, ?)
	`
	res, err := s.db.Exec(addSQL, e.Amount, e.Category, e.Date)
	if err != nil {
		return err
	}
	e.ID, err = res.LastInsertId()
	return err
}

func (s *Store) List() ([]Expense, error) {
	rows, err := s.db.Query(`
		SELECT id, amount, category, date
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
		err := rows.Scan(&e.ID, &e.Amount, &e.Category, &e.Date)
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

func (s *Store) Summary(month string) (map[string]int64, error) {
	start, err := time.Parse("2006-01", month)
	if err != nil {
		return nil, fmt.Errorf("faild to get mount: %w", err)
	}
	end := start.AddDate(0, 1, 0)

	rows, err := s.db.Query(`
		SELECT category, SUM(amount)
		FROM expenses
		WHERE date >= ? AND date < ?
		GROUP BY category
	`, start.Format("2006-01-02"), end.Format("2006-01-02"))
	if err != nil {
		return nil, fmt.Errorf("failed to search data: %w", err)
	}
	defer rows.Close()

	out := map[string]int64{}
	for rows.Next() {
		var cat string
		var sum int64
		if err := rows.Scan(&cat, &sum); err != nil {
			return nil, err
		}
		out[cat] = sum
	}
	return out, rows.Err()
}
