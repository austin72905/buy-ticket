package booking

import (
	"context"

	"buy-ticket/internal/apperror"
	"buy-ticket/internal/domain"
)

var ErrInsufficientStock = apperror.New("SOLD_OUT", "insufficient stock")

type StockStore interface {
	Reserve(ctx context.Context, section domain.Section, quantity int) error
	Release(ctx context.Context, section domain.Section, quantity int) error
	RebuildAll(ctx context.Context, sections []domain.Section) error
	ReconcileAll(ctx context.Context, sections []domain.Section) (StockReconcileResult, error)
}

type StockReconcileResult struct {
	Checked int
	Fixed   int
}
