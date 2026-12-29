package services

import (
	"context"
	"time"

	"csgrind/backend/internal/apperr"
	"csgrind/backend/internal/calendar"
	"csgrind/backend/internal/models"
	"csgrind/backend/internal/repositories"
)

// LandingView is the public landing-page payload.
type LandingView struct {
	TodayIST time.Time
	Program  ProgramInfo
	Quote    *models.Quote
}

// Landing returns the date, program phase/progress, and the IST day's quote.
func (s *ProgressService) Landing(ctx context.Context) (LandingView, error) {
	now := s.now()
	today := calendar.TodayIST(now)
	quote, err := s.QuoteForDate(ctx, today)
	if err != nil {
		return LandingView{}, err
	}
	return LandingView{
		TodayIST: today,
		Program:  programFor(now),
		Quote:    quote,
	}, nil
}

// QuoteForDate returns the quote for a civil date's day-of-year, or nil if the
// quote table has no row for that slot.
func (s *ProgressService) QuoteForDate(ctx context.Context, date time.Time) (*models.Quote, error) {
	quote, err := s.store.Quotes().GetByDayOfYear(ctx, date.YearDay())
	if err != nil {
		if repositories.IsNoRows(err) {
			return nil, nil
		}
		return nil, apperr.Internal(err)
	}
	return &quote, nil
}
