package services

import (
	"context"
	"errors"
	"math"
	"sort"
	"time"

	"github.com/google/uuid"

	"csgrind/backend/internal/apperr"
	"csgrind/backend/internal/calendar"
	"csgrind/backend/internal/models"
	"csgrind/backend/internal/repositories"
)

// ProgramInfo describes the program phase and day for an instant.
type ProgramInfo struct {
	Year             int
	StartDate        time.Time
	EndDate          time.Time
	Phase            calendar.Phase
	DayNumber        *int
	DisplayDayNumber int
	DaysUntilStart   int
	TotalDays        int
	YearProgressPct  float64
	CanComplete      bool
}

// StreakInfo is the effective streak returned by the API.
type StreakInfo struct {
	Current            int
	Longest            int
	TotalCompletedDays int
	LastCompletedDate  *time.Time
}

// ProgressInfo contains the progress percentages and counts.
type ProgressInfo struct {
	OverallPct          float64
	DSAPct              float64
	CoreCSPct           float64
	CompletedDays       int
	DSACompletedDays    int
	CoreCSCompletedDays int
	TotalDays           int
}

// DayCompletionInfo is the completion state for the viewed day.
type DayCompletionInfo struct {
	DSACompleted    bool
	CoreCompleted   bool
	DayCompleted    bool
	DSACompletedAt  *time.Time
	CoreCompletedAt *time.Time
	CompletedAt     *time.Time
}

// TrackDay is one track's schedule and resources for the day.
type TrackDay struct {
	Track     models.Track
	Schedule  *models.ScheduleEntry
	Resources []models.ResourceSummary
}

// TodayView is the dashboard payload.
type TodayView struct {
	TodayIST   time.Time
	Program    ProgramInfo
	Tracks     []TrackDay
	Completion DayCompletionInfo
	Streak     StreakInfo
	Progress   ProgressInfo
}

// CalendarDay is one cell in the annual activity calendar.
type CalendarDay struct {
	Date          time.Time
	DayNumber     int
	DSACompleted  bool
	CoreCompleted bool
	DayCompleted  bool
	IsToday       bool
	IsFuture      bool
}

// ProgressView is the progress page payload.
type ProgressView struct {
	TodayIST time.Time
	Program  ProgramInfo
	Streak   StreakInfo
	Progress ProgressInfo
	Calendar []CalendarDay
}

// ProgressService owns daily completions, streaks, and progress aggregates.
type ProgressService struct {
	store *repositories.Store
	now   func() time.Time
}

// ProgressOption customizes a ProgressService.
type ProgressOption func(*ProgressService)

// WithProgressClock overrides the service clock (used by tests).
func WithProgressClock(now func() time.Time) ProgressOption {
	return func(s *ProgressService) {
		if now != nil {
			s.now = now
		}
	}
}

// NewProgressService creates a ProgressService.
func NewProgressService(store *repositories.Store, opts ...ProgressOption) *ProgressService {
	s := &ProgressService{store: store, now: time.Now}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

func programFor(now time.Time) ProgramInfo {
	today := calendar.TodayIST(now)
	day := today.YearDay()
	total := calendar.DaysInYear(today.Year())
	return ProgramInfo{
		Year: today.Year(), StartDate: calendar.YearStart(today.Year()), EndDate: calendar.YearEnd(today.Year()),
		Phase: calendar.PhaseActive, DayNumber: &day, DisplayDayNumber: day,
		TotalDays: total, CanComplete: true,
		YearProgressPct: round1(float64(day) / float64(total) * 100),
	}
}

// EffectiveCurrentStreak projects the stored streak for the reference day.
func EffectiveCurrentStreak(stored models.Streak, todayIST time.Time, phase calendar.Phase) int {
	if stored.LastCompletedDate == nil {
		return 0
	}
	last := civil(todayIST, *stored.LastCompletedDate)
	today := civil(todayIST, todayIST)
	switch phase {
	case calendar.PhaseBeforeStart:
		return 0
	case calendar.PhaseActive:
		if last.Equal(today) || last.Equal(today.AddDate(0, 0, -1)) {
			return stored.CurrentStreak
		}
		return 0
	case calendar.PhaseAfterEnd:
		if last.Equal(calendar.YearEnd(todayIST.Year() - 1)) {
			return stored.CurrentStreak
		}
		return 0
	default:
		return 0
	}
}

// ComputeStreak recomputes the streak summary from completed dates.
func ComputeStreak(dates []time.Time) models.Streak {
	if len(dates) == 0 {
		return models.Streak{}
	}

	sorted := make([]time.Time, 0, len(dates))
	for _, d := range dates {
		dd := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.UTC)
		if len(sorted) == 0 || !sorted[len(sorted)-1].Equal(dd) {
			sorted = append(sorted, dd)
		}
	}
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Before(sorted[j]) })

	unique := sorted[:0]
	for _, day := range sorted {
		if len(unique) == 0 || !unique[len(unique)-1].Equal(day) {
			unique = append(unique, day)
		}
	}
	sorted = unique
	currentRun := 1
	longestRun := 1
	for i := 1; i < len(sorted); i++ {
		if sorted[i].Equal(sorted[i-1].AddDate(0, 0, 1)) {
			currentRun++
		} else {
			currentRun = 1
		}
		if currentRun > longestRun {
			longestRun = currentRun
		}
	}

	last := sorted[len(sorted)-1]
	return models.Streak{
		CurrentStreak:      currentRun,
		LongestStreak:      longestRun,
		TotalCompletedDays: len(sorted),
		LastCompletedDate:  &last,
	}
}

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}

func buildProgress(counts models.ProgressCounts, totalDays int) ProgressInfo {
	total := float64(totalDays)
	return ProgressInfo{
		OverallPct:          round1(float64(counts.DSACompletedDays+counts.CoreCSCompletedDays) / (total * 2) * 100),
		DSAPct:              round1(float64(counts.DSACompletedDays) / total * 100),
		CoreCSPct:           round1(float64(counts.CoreCSCompletedDays) / total * 100),
		CompletedDays:       counts.CompletedDays,
		DSACompletedDays:    counts.DSACompletedDays,
		CoreCSCompletedDays: counts.CoreCSCompletedDays,
		TotalDays:           totalDays,
	}
}

// Today returns the dashboard view for the current IST day.
func (s *ProgressService) Today(ctx context.Context, userID uuid.UUID) (TodayView, error) {
	return s.todayAt(ctx, userID, s.now())
}

func (s *ProgressService) todayAt(ctx context.Context, userID uuid.UUID, now time.Time) (TodayView, error) {
	program := programFor(now)
	today := calendar.TodayIST(now)

	view := TodayView{
		TodayIST: today,
		Program:  program,
		Tracks: []TrackDay{
			{Track: models.TrackDSA, Resources: []models.ResourceSummary{}},
			{Track: models.TrackCoreCS, Resources: []models.ResourceSummary{}},
		},
	}

	displayDate := today
	switch program.Phase {
	case calendar.PhaseBeforeStart:
		displayDate = program.StartDate
	case calendar.PhaseAfterEnd:
		displayDate = program.EndDate
	}

	entries, err := s.store.Schedules().GetForDate(ctx, displayDate)
	if err != nil {
		return TodayView{}, apperr.Internal(err)
	}
	for i := range entries {
		entry := entries[i]
		resources, err := s.store.Schedules().ListResourcesForSchedule(ctx, entry.TopicID, entry.SubtopicID)
		if err != nil {
			return TodayView{}, apperr.Internal(err)
		}
		for ti := range view.Tracks {
			if view.Tracks[ti].Track == entry.Track {
				e := entry
				view.Tracks[ti].Schedule = &e
				view.Tracks[ti].Resources = resources
			}
		}
	}

	if program.CanComplete {
		comp, err := s.store.Progress().GetCompletion(ctx, userID, today)
		if err != nil && !repositories.IsNoRows(err) {
			return TodayView{}, apperr.Internal(err)
		}
		if err == nil {
			view.Completion = DayCompletionInfo{
				DSACompleted:    comp.DSACompleted(),
				CoreCompleted:   comp.CoreCompleted(),
				DayCompleted:    comp.DayCompleted(),
				DSACompletedAt:  comp.DSACompletedAt,
				CoreCompletedAt: comp.CoreCompletedAt,
				CompletedAt:     comp.CompletedAt,
			}
		}
	}

	streak, err := s.streakAt(ctx, userID, today, program.Phase)
	if err != nil {
		return TodayView{}, err
	}
	view.Streak = streak

	counts, err := s.store.Progress().GetCounts(ctx, userID, today.Year())
	if err != nil {
		return TodayView{}, apperr.Internal(err)
	}
	view.Progress = buildProgress(counts, program.TotalDays)
	return view, nil
}

func (s *ProgressService) streakAt(ctx context.Context, userID uuid.UUID, todayIST time.Time, phase calendar.Phase) (StreakInfo, error) {
	stored, err := s.store.Progress().GetStreak(ctx, userID)
	if err != nil && !repositories.IsNoRows(err) {
		return StreakInfo{}, apperr.Internal(err)
	}
	if err != nil {
		stored = models.Streak{}
	}
	return StreakInfo{
		Current:            EffectiveCurrentStreak(stored, todayIST, phase),
		Longest:            stored.LongestStreak,
		TotalCompletedDays: stored.TotalCompletedDays,
		LastCompletedDate:  stored.LastCompletedDate,
	}, nil
}

// SetCompletion updates one or both tasks for today's program day. Values not
// present in the request keep their current state. The whole mutation and
// streak recomputation run in one transaction.
func (s *ProgressService) SetCompletion(ctx context.Context, userID uuid.UUID, dayNumber int, dsaCompleted, coreCompleted *bool) (TodayView, error) {
	if dsaCompleted == nil && coreCompleted == nil {
		return TodayView{}, apperr.Validation(map[string]string{"body": "provide dsa_completed and/or core_completed"})
	}

	now := s.now()
	today := calendar.TodayIST(now)
	program := programFor(now)

	if !program.CanComplete || program.DayNumber == nil || *program.DayNumber != dayNumber {
		details := map[string]any{"today_ist": today.Format(time.DateOnly)}
		if program.DayNumber != nil {
			details["today_day_number"] = *program.DayNumber
		} else {
			details["today_day_number"] = nil
		}
		return TodayView{}, apperr.Conflict(apperr.CodeCompletionClosed, "Only today's tasks can be changed.", details)
	}

	err := s.store.InTx(ctx, func(tx *repositories.Store) error {
		current, err := tx.Progress().GetCompletion(ctx, userID, today)
		if err != nil && !repositories.IsNoRows(err) {
			return err
		}
		wantDSA := false
		wantCore := false
		if err == nil {
			wantDSA = current.DSACompleted()
			wantCore = current.CoreCompleted()
		}
		if dsaCompleted != nil {
			wantDSA = *dsaCompleted
		}
		if coreCompleted != nil {
			wantCore = *coreCompleted
		}

		if _, err := tx.Progress().SetCompletion(ctx, userID, today, wantDSA, wantCore); err != nil {
			return err
		}
		dates, err := tx.Progress().ListCompletedDates(ctx, userID)
		if err != nil {
			return err
		}
		streak := ComputeStreak(dates)
		return tx.Progress().UpsertStreak(ctx, userID, streak)
	})
	if err != nil {
		var appErr *apperr.Error
		if errors.As(err, &appErr) {
			return TodayView{}, appErr
		}
		return TodayView{}, apperr.Internal(err)
	}

	return s.todayAt(ctx, userID, now)
}

// Progress returns aggregates and the full annual activity calendar.
func (s *ProgressService) Progress(ctx context.Context, userID uuid.UUID) (ProgressView, error) {
	now := s.now()
	today := calendar.TodayIST(now)
	program := programFor(now)

	streak, err := s.streakAt(ctx, userID, today, program.Phase)
	if err != nil {
		return ProgressView{}, err
	}
	counts, err := s.store.Progress().GetCounts(ctx, userID, today.Year())
	if err != nil {
		return ProgressView{}, apperr.Internal(err)
	}
	entries, err := s.store.Progress().ListCalendar(ctx, userID, today.Year())
	if err != nil {
		return ProgressView{}, apperr.Internal(err)
	}

	byDate := make(map[string]models.CalendarEntry, len(entries))
	for _, entry := range entries {
		byDate[entry.ScheduleDate.Format(time.DateOnly)] = entry
	}

	calendarDays := make([]CalendarDay, 0, program.TotalDays)
	for day := 1; day <= program.TotalDays; day++ {
		date, err := calendar.DateInYear(program.Year, day)
		if err != nil {
			return ProgressView{}, apperr.Internal(err)
		}
		entry, ok := byDate[date.Format(time.DateOnly)]
		cd := CalendarDay{
			Date:      date,
			DayNumber: day,
			IsToday:   date.Equal(today),
			IsFuture:  date.After(today),
		}
		if ok {
			cd.DSACompleted = entry.DSACompletedAt != nil
			cd.CoreCompleted = entry.CoreCompletedAt != nil
			cd.DayCompleted = entry.CompletedAt != nil
		}
		calendarDays = append(calendarDays, cd)
	}

	return ProgressView{
		TodayIST: today,
		Program:  program,
		Streak:   streak,
		Progress: buildProgress(counts, program.TotalDays),
		Calendar: calendarDays,
	}, nil
}

func civil(ref, value time.Time) time.Time {
	_ = ref
	return time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, time.UTC)
}

// RoadmapView is the full-year roadmap payload.
type RoadmapView struct {
	TodayIST time.Time
	Program  ProgramInfo
	Days     []models.RoadmapDay
}

// Roadmap returns all scheduled days grouped by program day.
func (s *ProgressService) Roadmap(ctx context.Context) (RoadmapView, error) {
	now := s.now()
	days, err := s.store.Schedules().ListRoadmap(ctx, calendar.TodayIST(now).Year())
	if err != nil {
		return RoadmapView{}, apperr.Internal(err)
	}
	return RoadmapView{
		TodayIST: calendar.TodayIST(now),
		Program:  programFor(now),
		Days:     days,
	}, nil
}
