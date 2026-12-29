package repositories

import (
	"context"
	"fmt"

	"csgrind/backend/internal/db/sqlc"
	"csgrind/backend/internal/models"
)

// QuoteRepository owns motivational quote reads.
type QuoteRepository struct {
	q *sqlc.Queries
}

// Quotes returns quote queries bound to this store.
func (s *Store) Quotes() *QuoteRepository { return &QuoteRepository{q: s.q} }

// GetByDayOfYear returns the quote for a day-of-year slot, or pgx.ErrNoRows.
func (r *QuoteRepository) GetByDayOfYear(ctx context.Context, dayOfYear int) (models.Quote, error) {
	row, err := r.q.GetQuoteByDayOfYear(ctx, int16(dayOfYear))
	if err != nil {
		return models.Quote{}, fmt.Errorf("get quote for day %d: %w", dayOfYear, err)
	}
	return models.Quote{Text: row.Quote, Author: row.Author}, nil
}
