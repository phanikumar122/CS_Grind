package services

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"csgrind/backend/internal/apperr"
	"csgrind/backend/internal/calendar"
	"csgrind/backend/internal/models"
	"csgrind/backend/internal/repositories"
	"csgrind/backend/internal/testutil"
)

func date(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func TestComputeStreak(t *testing.T) {
	t.Parallel()

	empty := ComputeStreak(nil)
	if empty.CurrentStreak != 0 || empty.LongestStreak != 0 || empty.TotalCompletedDays != 0 || empty.LastCompletedDate != nil {
		t.Fatalf("empty streak = %+v", empty)
	}

	// Two separate runs: 3 days (10-12) and 1 day (14); the current run is 1.
	got := ComputeStreak([]time.Time{
		date(2027, 3, 10), date(2027, 3, 11), date(2027, 3, 12), date(2027, 3, 14), date(2027, 3, 14),
	})
	if got.CurrentStreak != 1 || got.LongestStreak != 3 || got.TotalCompletedDays != 4 {
		t.Fatalf("streak = %+v, want current=1 longest=3 total=4", got)
	}
	if got.LastCompletedDate == nil || got.LastCompletedDate.Format(time.DateOnly) != "2027-03-14" {
		t.Fatalf("last completed = %v", got.LastCompletedDate)
	}

	// Unsorted input is still handled.
	got = ComputeStreak([]time.Time{date(2027, 1, 3), date(2027, 1, 1), date(2027, 1, 2)})
	if got.CurrentStreak != 3 || got.LongestStreak != 3 || got.TotalCompletedDays != 3 {
		t.Fatalf("unsorted streak = %+v", got)
	}

	// A full 365-day chain.
	all := make([]time.Time, 0, calendar.TotalDays)
	for d := 1; d <= calendar.TotalDays; d++ {
		dd, _ := calendar.DateOfDayNumber(d)
		all = append(all, dd)
	}
	got = ComputeStreak(all)
	if got.CurrentStreak != 365 || got.LongestStreak != 365 || got.TotalCompletedDays != 365 {
		t.Fatalf("full-year streak = %+v", got)
	}
}

func TestEffectiveCurrentStreak(t *testing.T) {
	t.Parallel()

	last := date(2027, 3, 14)
	stored := models.Streak{CurrentStreak: 4, LongestStreak: 7, TotalCompletedDays: 10, LastCompletedDate: &last}

	tests := []struct {
		name  string
		today time.Time
		phase calendar.Phase
		want  int
	}{
		{"completed today", date(2027, 3, 14), calendar.PhaseActive, 4},
		{"completed yesterday, today in progress", date(2027, 3, 15), calendar.PhaseActive, 4},
		{"missed a full day", date(2027, 3, 16), calendar.PhaseActive, 0},
		{"before program", date(2026, 12, 31), calendar.PhaseBeforeStart, 0},
		{"after program ending Dec 31", date(2028, 1, 1), calendar.PhaseAfterEnd, 0},
	}
	for _, tt := range tests {
		if got := EffectiveCurrentStreak(stored, tt.today, tt.phase); got != tt.want {
			t.Errorf("%s: EffectiveCurrentStreak = %d, want %d", tt.name, got, tt.want)
		}
	}

	// Finishing on Dec 31 keeps the final streak visible in review mode.
	dec31 := date(2027, 12, 31)
	final := models.Streak{CurrentStreak: 9, LongestStreak: 12, TotalCompletedDays: 100, LastCompletedDate: &dec31}
	if got := EffectiveCurrentStreak(final, date(2028, 2, 1), calendar.PhaseAfterEnd); got != 9 {
		t.Errorf("after program with Dec 31 completion = %d, want 9", got)
	}

	// Ending on Dec 30 does not count as finishing the final day.
	dec30 := date(2027, 12, 30)
	notFinal := models.Streak{CurrentStreak: 9, LongestStreak: 12, TotalCompletedDays: 100, LastCompletedDate: &dec30}
	if got := EffectiveCurrentStreak(notFinal, date(2028, 1, 1), calendar.PhaseAfterEnd); got != 0 {
		t.Errorf("after program without Dec 31 completion = %d, want 0", got)
	}
}

func TestProgramForEveryYear(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		now              time.Time
		year, day, total int
	}{
		{time.Date(2026, 12, 29, 12, 0, 0, 0, calendar.IST), 2026, 363, 365},
		{time.Date(2027, 3, 14, 10, 0, 0, 0, calendar.IST), 2027, 73, 365},
		{time.Date(2027, 12, 31, 18, 30, 0, 0, time.UTC), 2028, 1, 366},
		{time.Date(2028, 2, 29, 10, 0, 0, 0, calendar.IST), 2028, 60, 366},
		{time.Date(2028, 12, 31, 10, 0, 0, 0, calendar.IST), 2028, 366, 366},
		{time.Date(2029, 1, 1, 10, 0, 0, 0, calendar.IST), 2029, 1, 365},
	} {
		got := programFor(tc.now)
		if got.Year != tc.year || got.Phase != calendar.PhaseActive || !got.CanComplete || got.DayNumber == nil || *got.DayNumber != tc.day || got.TotalDays != tc.total || got.DisplayDayNumber != tc.day || got.DaysUntilStart != 0 {
			t.Fatalf("programFor(%s) = %+v", tc.now, got)
		}
		if got.StartDate.Format(time.DateOnly) != calendar.YearStart(tc.year).Format(time.DateOnly) || got.EndDate.Format(time.DateOnly) != calendar.YearEnd(tc.year).Format(time.DateOnly) {
			t.Fatalf("wrong year boundaries: %+v", got)
		}
	}
}

func TestProgressCompletionAndStreakIntegration(t *testing.T) {
	testDB := testutil.NewMigratedDB(t)
	ctx := context.Background()
	store := repositories.New(testDB.Pool)
	fixture := testutil.SeedMinimalCurriculum(t, testDB.Pool)
	for _, dayNumber := range []int{71, 72, 73, 74} {
		fixture.InsertDay(t, testDB.Pool, dayNumber)
	}
	userID := testutil.CreateUser(t, testDB.Pool, "grinder@example.com")

	// Add resources around day 73's DSA topic to verify visibility filtering.
	categoryID := mustQueryID(t, testDB.Pool, `INSERT INTO resource_categories (name, slug, display_order) VALUES ('Video', 'video', 1) RETURNING id`)
	insertResource(t, testDB.Pool, "Approved Topic Resource", strings.Repeat("a", 64), "APPROVED", &categoryID)
	insertResource(t, testDB.Pool, "Approved Subtopic Resource", strings.Repeat("b", 64), "APPROVED", nil)
	insertResource(t, testDB.Pool, "Pending Resource", strings.Repeat("c", 64), "PENDING", nil)
	insertResource(t, testDB.Pool, "Deleted Resource", strings.Repeat("d", 64), "APPROVED", nil)
	if _, err := testDB.Pool.Exec(ctx, `UPDATE resources SET deleted_at = now() WHERE title = 'Deleted Resource'`); err != nil {
		t.Fatalf("mark resource deleted: %v", err)
	}
	for _, title := range []string{"Approved Topic Resource", "Pending Resource", "Deleted Resource"} {
		mustExecQuery(t, testDB.Pool,
			`INSERT INTO resource_topics (resource_id, topic_id)
			 SELECT id, $1 FROM resources WHERE title = $2`, fixture.DSATopic, title)
	}
	mustExecQuery(t, testDB.Pool,
		`INSERT INTO resource_topics (resource_id, topic_id, subtopic_id)
		 SELECT id, $1, $2 FROM resources WHERE title = 'Approved Subtopic Resource'`, fixture.DSATopic, fixture.DSASubtopic)

	svc := NewProgressService(store)
	now := time.Date(2027, 3, 14, 4, 30, 0, 0, time.UTC) // 10:00 IST, day 73
	svc.now = func() time.Time { return now }

	today, err := svc.Today(ctx, userID)
	if err != nil {
		t.Fatalf("Today() error = %v", err)
	}
	if today.Program.Phase != calendar.PhaseActive || today.Program.DayNumber == nil || *today.Program.DayNumber != 73 {
		t.Fatalf("unexpected program: %+v", today.Program)
	}
	if today.TodayIST.Format(time.DateOnly) != "2027-03-14" {
		t.Fatalf("today_ist = %s", today.TodayIST.Format(time.DateOnly))
	}
	if len(today.Tracks) != 2 || today.Tracks[0].Schedule == nil || today.Tracks[1].Schedule == nil {
		t.Fatalf("tracks = %+v", today.Tracks)
	}
	if today.Tracks[0].Schedule.TopicTitle != "Arrays" || today.Tracks[1].Schedule.TopicTitle != "Processes" {
		t.Fatalf("schedule topics = %q, %q", today.Tracks[0].Schedule.TopicTitle, today.Tracks[1].Schedule.TopicTitle)
	}
	if got := len(today.Tracks[0].Resources); got != 2 {
		t.Fatalf("visible DSA resources = %d, want 2 (approved, non-deleted)", got)
	} else if today.Tracks[0].Resources[0].Title != "Approved Topic Resource" || today.Tracks[0].Resources[1].Title != "Approved Subtopic Resource" {
		t.Fatalf("unexpected resource order: %+v", today.Tracks[0].Resources)
	}

	// Mark only DSA: day is not complete and the streak has not started.
	tr := true
	view, err := svc.SetCompletion(ctx, userID, 73, &tr, nil)
	if err != nil {
		t.Fatalf("SetCompletion(DSA) error = %v", err)
	}
	if !view.Completion.DSACompleted || view.Completion.CoreCompleted || view.Completion.DayCompleted {
		t.Fatalf("completion after DSA only = %+v", view.Completion)
	}
	if view.Streak.Current != 0 || view.Streak.Longest != 0 || view.Streak.TotalCompletedDays != 0 {
		t.Fatalf("streak after DSA only = %+v", view.Streak)
	}
	if view.Progress.DSACompletedDays != 1 || view.Progress.CoreCSCompletedDays != 0 || view.Progress.CompletedDays != 0 {
		t.Fatalf("progress after DSA only = %+v", view.Progress)
	}
	firstDSAAt := view.Completion.DSACompletedAt
	if firstDSAAt == nil {
		t.Fatal("DSACompletedAt is nil")
	}

	// Re-sending true is idempotent and keeps the original timestamp.
	view, err = svc.SetCompletion(ctx, userID, 73, &tr, nil)
	if err != nil {
		t.Fatalf("idempotent SetCompletion error = %v", err)
	}
	if view.Completion.DSACompletedAt == nil || !view.Completion.DSACompletedAt.Equal(*firstDSAAt) {
		t.Fatalf("DSA timestamp changed on idempotent request: %v -> %v", firstDSAAt, view.Completion.DSACompletedAt)
	}

	// Mark Core CS: the day completes and the streak begins.
	view, err = svc.SetCompletion(ctx, userID, 73, nil, &tr)
	if err != nil {
		t.Fatalf("SetCompletion(Core) error = %v", err)
	}
	if !view.Completion.DayCompleted || view.Completion.CompletedAt == nil {
		t.Fatalf("day not complete after both tasks: %+v", view.Completion)
	}
	if view.Streak.Current != 1 || view.Streak.Longest != 1 || view.Streak.TotalCompletedDays != 1 {
		t.Fatalf("streak after first full day = %+v", view.Streak)
	}
	if view.Progress.CompletedDays != 1 || view.Progress.DSACompletedDays != 1 || view.Progress.CoreCSCompletedDays != 1 {
		t.Fatalf("progress after first full day = %+v", view.Progress)
	}
	if view.Progress.OverallPct != 0.3 || view.Progress.DSAPct != 0.3 || view.Progress.CoreCSPct != 0.3 {
		t.Fatalf("percentages = %+v, want 0.3", view.Progress)
	}

	// Next day, before completing anything, yesterday's streak is still alive.
	now = time.Date(2027, 3, 15, 4, 30, 0, 0, time.UTC) // day 74, 10:00 IST
	view, err = svc.Today(ctx, userID)
	if err != nil {
		t.Fatalf("Today(day 74) error = %v", err)
	}
	if view.Streak.Current != 1 {
		t.Fatalf("current streak in progress = %d, want 1", view.Streak.Current)
	}

	// Complete day 74 -> streak becomes 2.
	if _, err := svc.SetCompletion(ctx, userID, 74, &tr, &tr); err != nil {
		t.Fatalf("SetCompletion(day 74) error = %v", err)
	}
	view, err = svc.Today(ctx, userID)
	if err != nil {
		t.Fatalf("Today(day 74 after completion) error = %v", err)
	}
	if view.Streak.Current != 2 || view.Streak.Longest != 2 || view.Streak.TotalCompletedDays != 2 {
		t.Fatalf("streak after two full days = %+v", view.Streak)
	}

	// Unmarking DSA on day 74 removes the full day and recomputes the streak.
	fl := false
	view, err = svc.SetCompletion(ctx, userID, 74, &fl, nil)
	if err != nil {
		t.Fatalf("SetCompletion(unmark DSA) error = %v", err)
	}
	if view.Completion.DayCompleted || view.Completion.CompletedAt != nil || !view.Completion.CoreCompleted {
		t.Fatalf("completion after unmarking DSA = %+v", view.Completion)
	}
	if view.Streak.Current != 1 || view.Streak.Longest != 1 || view.Streak.TotalCompletedDays != 1 {
		t.Fatalf("streak after unmarking = %+v, want current=1 longest=1 total=1 (recomputed from actual completed days)", view.Streak)
	}

	// Progress calendar reflects each day accurately.
	progress, err := svc.Progress(ctx, userID)
	if err != nil {
		t.Fatalf("Progress() error = %v", err)
	}
	if len(progress.Calendar) != 365 {
		t.Fatalf("calendar length = %d, want 365", len(progress.Calendar))
	}
	day73 := progress.Calendar[72]
	day74 := progress.Calendar[73]
	if day73.DayNumber != 73 || !day73.DayCompleted || !day73.DSACompleted || !day73.CoreCompleted {
		t.Fatalf("calendar day 73 = %+v", day73)
	}
	if day74.DayNumber != 74 || day74.DayCompleted || day74.DSACompleted || !day74.CoreCompleted || !day74.IsToday {
		t.Fatalf("calendar day 74 = %+v", day74)
	}
	if progress.Calendar[0].IsFuture {
		t.Fatal("day 1 should not be future on day 74")
	}
	if progress.Streak.Current != 1 || progress.Streak.Longest != 1 {
		t.Fatalf("progress streak = %+v", progress.Streak)
	}

	// The next day with no completion lets the streak expire without any cron job.
	now = time.Date(2027, 3, 16, 4, 30, 0, 0, time.UTC) // day 75
	view, err = svc.Today(ctx, userID)
	if err != nil {
		t.Fatalf("Today(day 75) error = %v", err)
	}
	if view.Streak.Current != 0 || view.Streak.Longest != 1 || view.Streak.TotalCompletedDays != 1 {
		t.Fatalf("streak after missing a day = %+v", view.Streak)
	}

	// Past and future days are read-only.
	_, err = svc.SetCompletion(ctx, userID, 72, &tr, &tr)
	requireAppError(t, err, 409, apperr.CodeCompletionClosed)
	_, err = svc.SetCompletion(ctx, userID, 74, &tr, &tr)
	requireAppError(t, err, 409, apperr.CodeCompletionClosed)
	_, err = svc.SetCompletion(ctx, userID, 75, nil, nil)
	validateErr := requireAppError(t, err, 422, apperr.CodeValidation)
	_ = validateErr

	// A stale day number remains rejected, even across different years.
	now = time.Date(2026, 12, 29, 4, 30, 0, 0, time.UTC)
	_, err = svc.SetCompletion(ctx, userID, 1, &tr, &tr)
	requireAppError(t, err, 409, apperr.CodeCompletionClosed)
	now = time.Date(2028, 1, 2, 4, 30, 0, 0, time.UTC)
	_, err = svc.SetCompletion(ctx, userID, 365, &tr, &tr)
	requireAppError(t, err, 409, apperr.CodeCompletionClosed)
}

func TestCompletionWithoutCurriculumStillWorks(t *testing.T) {
	testDB := testutil.NewMigratedDB(t)
	ctx := context.Background()
	svc := NewProgressService(repositories.New(testDB.Pool))
	userID := testutil.CreateUser(t, testDB.Pool, "nocurriculum@example.com")
	svc.now = func() time.Time { return time.Date(2027, 1, 1, 4, 30, 0, 0, time.UTC) } // 10:00 IST, day 1

	view, err := svc.Today(ctx, userID)
	if err != nil {
		t.Fatalf("Today() error = %v", err)
	}
	if len(view.Tracks) != 2 || view.Tracks[0].Schedule != nil || view.Tracks[1].Schedule != nil {
		t.Fatalf("expected generic tracks with nil schedule, got %+v", view.Tracks)
	}
	if !view.Program.CanComplete {
		t.Fatal("CanComplete = false, want true for generic daily grind")
	}

	tr := true
	view, err = svc.SetCompletion(ctx, userID, 1, &tr, &tr)
	if err != nil {
		t.Fatalf("SetCompletion() error = %v", err)
	}
	if !view.Completion.DayCompleted || view.Streak.Current != 1 {
		t.Fatalf("generic completion failed: completion=%+v streak=%+v", view.Completion, view.Streak)
	}
}

func TestConcurrentCompletionIsIdempotent(t *testing.T) {
	testDB := testutil.NewMigratedDB(t)
	ctx := context.Background()
	store := repositories.New(testDB.Pool)
	fixture := testutil.SeedMinimalCurriculum(t, testDB.Pool)
	fixture.InsertDay(t, testDB.Pool, 73)
	userID := testutil.CreateUser(t, testDB.Pool, "race@example.com")
	svc := NewProgressService(store)
	svc.now = func() time.Time { return time.Date(2027, 3, 14, 4, 30, 0, 0, time.UTC) }

	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			tr := true
			_, err := svc.SetCompletion(ctx, userID, 73, &tr, &tr)
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent SetCompletion error = %v", err)
		}
	}

	var completions, total int
	if err := testDB.Pool.QueryRow(ctx, `SELECT count(*) FROM daily_completions WHERE user_id = $1`, userID).Scan(&completions); err != nil {
		t.Fatalf("count completions: %v", err)
	}
	if err := testDB.Pool.QueryRow(ctx, `SELECT total_completed_days FROM streaks WHERE user_id = $1`, userID).Scan(&total); err != nil {
		t.Fatalf("read streak: %v", err)
	}
	if completions != 1 || total != 1 {
		t.Fatalf("after concurrent completion: rows=%d streak_total=%d, want 1 and 1", completions, total)
	}
}

func TestLandingQuoteAndProgram(t *testing.T) {
	testDB := testutil.NewMigratedDB(t)
	ctx := context.Background()
	svc := NewProgressService(repositories.New(testDB.Pool))
	svc.now = func() time.Time { return time.Date(2026, 12, 29, 4, 30, 0, 0, time.UTC) }

	landing, err := svc.Landing(ctx)
	if err != nil {
		t.Fatalf("Landing() error = %v", err)
	}
	if landing.Quote != nil {
		t.Fatalf("quote = %+v, want nil when quotes table is empty", landing.Quote)
	}
	if landing.Program.Phase != calendar.PhaseActive || landing.Program.Year != 2026 || landing.Program.DayNumber == nil || *landing.Program.DayNumber != 363 {
		t.Fatalf("program = %+v", landing.Program)
	}

	// 2026-12-29 is day-of-year 363.
	if _, err := testDB.Pool.Exec(ctx,
		`INSERT INTO motivational_quotes (day_of_year, quote, author) VALUES (363, 'Keep showing up.', 'Test Author')`); err != nil {
		t.Fatalf("insert quote: %v", err)
	}
	landing, err = svc.Landing(ctx)
	if err != nil {
		t.Fatalf("Landing(with quote) error = %v", err)
	}
	if landing.Quote == nil || landing.Quote.Text != "Keep showing up." || landing.Quote.Author == nil || *landing.Quote.Author != "Test Author" {
		t.Fatalf("quote = %+v", landing.Quote)
	}

	// Active phase: Day 1 on 2027-01-01 IST.
	svc.now = func() time.Time { return time.Date(2026, 12, 31, 18, 30, 0, 0, time.UTC) }
	landing, err = svc.Landing(ctx)
	if err != nil {
		t.Fatalf("Landing(day 1) error = %v", err)
	}
	if landing.TodayIST.Format(time.DateOnly) != "2027-01-01" || landing.Program.Phase != calendar.PhaseActive ||
		landing.Program.DayNumber == nil || *landing.Program.DayNumber != 1 {
		t.Fatalf("day 1 landing = %+v today=%s", landing.Program, landing.TodayIST.Format(time.DateOnly))
	}
}

func mustQueryID(t *testing.T, pool *pgxpool.Pool, query string, args ...any) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	if err := pool.QueryRow(t.Context(), query, args...).Scan(&id); err != nil {
		t.Fatalf("query returning id: %v", err)
	}
	return id
}

func mustExecQuery(t *testing.T, pool *pgxpool.Pool, query string, args ...any) {
	t.Helper()
	if _, err := pool.Exec(t.Context(), query, args...); err != nil {
		t.Fatalf("fixture exec: %v", err)
	}
}

func insertResource(t *testing.T, pool *pgxpool.Pool, title, hash, approval string, categoryID *uuid.UUID) {
	t.Helper()
	_, err := pool.Exec(t.Context(),
		`INSERT INTO resources (title, url, normalized_url, url_hash, approval_status, source, category_id)
		 VALUES ($1, $2, $3, $4, $5::resource_approval_status, 'ADMIN', $6)`,
		title, "https://example.com/"+hash[:8], "https://example.com/"+hash[:8], hash, approval, categoryID)
	if err != nil {
		t.Fatalf("insert fixture resource %q: %v", title, err)
	}
}

func TestRecurringYearsPreserveHistoryAndStreak(t *testing.T) {
	testDB := testutil.NewMigratedDB(t)
	ctx := context.Background()
	store := repositories.New(testDB.Pool)
	fixture := testutil.SeedMinimalCurriculum(t, testDB.Pool)
	for day := 1; day <= 365; day++ {
		fixture.InsertDay(t, testDB.Pool, day)
	}
	userID := testutil.CreateUser(t, testDB.Pool, "recurring@example.com")
	otherID := testutil.CreateUser(t, testDB.Pool, "other-year@example.com")
	svc := NewProgressService(store)
	now := time.Date(2027, 12, 31, 10, 0, 0, 0, calendar.IST)
	svc.now = func() time.Time { return now }
	yes := true
	if _, err := svc.SetCompletion(ctx, userID, 365, &yes, &yes); err != nil {
		t.Fatal(err)
	}
	now = now.AddDate(0, 0, 1)
	view, err := svc.SetCompletion(ctx, userID, 1, &yes, &yes)
	if err != nil {
		t.Fatal(err)
	}
	if view.Streak.Current != 2 || view.Progress.CompletedDays != 1 || view.Program.TotalDays != 366 {
		t.Fatalf("rollover = %+v", view)
	}
	progress, err := svc.Progress(ctx, userID)
	if err != nil {
		t.Fatal(err)
	}
	if len(progress.Calendar) != 366 || !progress.Calendar[0].DayCompleted || progress.Calendar[59].Date.Format(time.DateOnly) != "2028-02-29" {
		t.Fatalf("leap calendar = %+v", progress)
	}
	other, err := svc.Progress(ctx, otherID)
	if err != nil || other.Progress.CompletedDays != 0 {
		t.Fatalf("user isolation: %+v, %v", other, err)
	}
	roadmap, err := svc.Roadmap(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(roadmap.Days) != 366 {
		t.Fatalf("roadmap days = %d", len(roadmap.Days))
	}
	for i, day := range roadmap.Days {
		want, _ := calendar.DateInYear(2028, i+1)
		if day.DayNumber != i+1 || !day.ScheduledDate.Equal(want) {
			t.Fatalf("roadmap day %d = %+v", i, day)
		}
	}
	if !strings.HasPrefix(roadmap.Days[59].DSA.SubtopicTitle, "Leap day review: ") || strings.HasPrefix(roadmap.Days[58].DSA.SubtopicTitle, "Leap day review: ") {
		t.Fatal("leap review must not mutate Feb 28")
	}
	for _, day := range []int{59, 60, 61, 366} {
		when, _ := calendar.DateInYear(2028, day)
		schedules, err := store.Schedules().GetForDate(ctx, when)
		if err != nil || len(schedules) != 2 {
			t.Fatalf("schedule %d: %v", day, err)
		}
		if schedules[0].SubtopicTitle != roadmap.Days[day-1].DSA.SubtopicTitle {
			t.Fatalf("dashboard/roadmap mismatch on %s", when)
		}
	}
	now = time.Date(2028, 12, 31, 10, 0, 0, 0, calendar.IST)
	if _, err := svc.SetCompletion(ctx, otherID, 366, &yes, &yes); err != nil {
		t.Fatalf("leap year final-day completion: %v", err)
	}
	now = time.Date(2029, 1, 1, 10, 0, 0, 0, calendar.IST)
	progress, err = svc.Progress(ctx, userID)
	if err != nil || len(progress.Calendar) != 365 || progress.Progress.CompletedDays != 0 || progress.Streak.Longest != 2 {
		t.Fatalf("next year: %+v, %v", progress, err)
	}
	var count int
	if err := testDB.Pool.QueryRow(ctx, `SELECT count(*) FROM daily_completions WHERE user_id = $1`, userID).Scan(&count); err != nil || count != 2 {
		t.Fatalf("history count=%d, err=%v", count, err)
	}
}
