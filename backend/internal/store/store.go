package store

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/return-err/kakeibo/internal/apperror"
	"github.com/return-err/kakeibo/internal/model"
)

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) Add(e *model.Expense) error {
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

func (s *Store) List() ([]model.Expense, error) {
	rows, err := s.db.Query(`
		SELECT id, amount, category, date
		FROM expenses
		ORDER BY date DESC, id DESC
		`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []model.Expense{}
	for rows.Next() {
		var e model.Expense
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

func (s *Store) Summary(month string) ([]model.Category, error) {
	start, err := time.Parse("2006-01", month)
	if err != nil {
		return nil, fmt.Errorf("parse month %q: %w", month, err)
	}
	end := start.AddDate(0, 1, 0)

	rows, err := s.db.Query(`
		SELECT category, SUM(amount)
		FROM expenses
		WHERE date >= ? AND date < ?
		GROUP BY category
		ORDER BY SUM(amount) DESC
	`, start.Format("2006-01-02"), end.Format("2006-01-02"))
	if err != nil {
		return nil, fmt.Errorf("query summary: %w", err)
	}
	defer rows.Close()

	out := []model.Category{}
	for rows.Next() {
		var item model.Category
		if err := rows.Scan(&item.Category, &item.Total); err != nil {
			return nil, fmt.Errorf("scan summary row: %w", err)
		}
		out = append(out, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate summary rows: %w", err)
	}
	return out, nil
}
