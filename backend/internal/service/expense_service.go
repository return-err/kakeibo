package service

import (
	"fmt"

	"github.com/return-err/kakeibo/internal/model"
	"github.com/return-err/kakeibo/internal/store"
)

type ExpenseService struct {
	store *store.Store
}

func NewExpenseService(store *store.Store) *ExpenseService {
	return &ExpenseService{store: store}
}

func (s *ExpenseService) Summary(month string) (model.Summary, error) {
	categories, err := s.store.Summary(month)
	if err != nil {
		return model.Summary{}, fmt.Errorf("expense service summary: %w", err)
	}

	var total int64
	for _, category := range categories {
		total += category.Amount
	}
	return model.Summary{
		Month:      month,
		Total:      total,
		Categories: categories,
	}, nil
}

func (s *ExpenseService) Add(e *model.Expense) error {
	return s.store.Add(e)
}

func (s *ExpenseService) List() ([]model.Expense, error) {
	return s.store.List()
}

func (s *ExpenseService) Delete(id int64) error {
	return s.store.Delete(id)
}
