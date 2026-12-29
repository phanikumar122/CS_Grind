package services

import (
	"context"
	"testing"
	"time"

	"csgrind/backend/internal/calendar"
	"csgrind/backend/internal/models"
	"csgrind/backend/internal/repositories"
	"csgrind/backend/internal/testutil"
)

func TestReviewBacklogAndReflections(t *testing.T) {
	d := testutil.NewMigratedDB(t)
	ctx := context.Background()
	store := repositories.New(d.Pool)
	c := testutil.SeedMinimalCurriculum(t, d.Pool)
	for day := 1; day <= 16; day++ {
		c.InsertDay(t, d.Pool, day)
	}
	id := testutil.CreateUser(t, d.Pool, "review@example.com")
	other := testutil.CreateUser(t, d.Pool, "other@example.com")
	if _, err := d.Pool.Exec(ctx, `UPDATE users SET created_at='2027-01-03 20:00:00+00' WHERE id=$1`, id); err != nil {
		t.Fatal(err)
	}
	svc := NewReviewService(store)
	svc.now = func() time.Time { return time.Date(2027, 1, 6, 12, 0, 0, 0, time.UTC) }
	// Jan 3 at 20:00 UTC is Jan 4 IST: sessions before joining are not missed.
	if _, err := store.Progress().SetCompletion(ctx, id, calendar.CivilDate(2027, 1, 4), true, false); err != nil {
		t.Fatal(err)
	}
	view, err := svc.View(ctx, id, "")
	if err != nil {
		t.Fatal(err)
	}
	if view.WeekStart != "2027-01-04" || view.AccountStart != "2027-01-04" || view.Completed != 1 || view.Missed != 3 || len(view.Backlog) != 3 || len(view.Upcoming) != 12 {
		t.Fatalf("unexpected weekly view: %+v", view)
	}
	if err := svc.SetCatchup(ctx, id, "2027-01-04", models.TrackCoreCS, true); err != nil {
		t.Fatal(err)
	}
	if err := svc.SetCatchup(ctx, id, "2027-01-04", models.TrackCoreCS, true); err != nil {
		t.Fatal("idempotent catchup failed", err)
	}
	view, err = svc.View(ctx, id, "")
	if err != nil {
		t.Fatal(err)
	}
	if view.CaughtUp != 1 || view.Missed != 2 || view.Completed != 1 {
		t.Fatalf("catchup altered wrong counts %+v", view)
	}
	counts, err := store.Progress().GetCounts(ctx, id, 2027)
	if err != nil || counts.DSACompletedDays != 1 || counts.CoreCSCompletedDays != 0 || counts.CompletedDays != 0 {
		t.Fatalf("catchup changed annual progress: %+v %v", counts, err)
	}
	otherView, err := svc.View(ctx, other, "")
	if err != nil {
		t.Fatal(err)
	}
	if otherView.CaughtUp != 0 {
		t.Fatal("cross-user catchup leak")
	}
	if err := svc.SetCatchup(ctx, id, "2027-01-04", models.TrackCoreCS, false); err != nil {
		t.Fatal(err)
	}
	for _, date := range []string{"2027-01-03", "2027-01-06", "2027-01-07", "bad-date"} {
		if err := svc.SetCatchup(ctx, id, date, models.TrackDSA, true); err == nil {
			t.Fatalf("invalid catchup accepted %s", date)
		}
	}
	if err := svc.SetCatchup(ctx, id, "2027-01-04", models.TrackDSA, true); err == nil {
		t.Fatal("on-time session accepted as catchup")
	}
	if err := svc.SetCatchup(ctx, id, "2027-01-05", models.Track("bad"), true); err == nil {
		t.Fatal("bad track accepted")
	}
	if err := svc.SaveReflection(ctx, id, "2027-01-04", "Understand scheduling. Revisit arrays."); err != nil {
		t.Fatal(err)
	}
	view, err = svc.View(ctx, id, "")
	if err != nil || view.Reflection != "Understand scheduling. Revisit arrays." {
		t.Fatalf("reflection did not persist: %v", err)
	}
	if text, err := store.WeeklyReflection(ctx, other, calendar.CivilDate(2027, 1, 4)); err != nil || text != "" {
		t.Fatal("reflection crossed user boundary")
	}
	for _, week := range []string{"2027-01-05", "2027-01-11", "2026-12-28", "bad-date"} {
		if _, err := svc.View(ctx, id, week); err == nil {
			t.Fatalf("invalid week accepted %s", week)
		}
	}
	if err := svc.SaveReflection(ctx, id, "", ""); err == nil {
		t.Fatal("undated reflection accepted")
	}
	if err := svc.SaveReflection(ctx, id, "2027-01-04", string(make([]rune, 4001))); err == nil {
		t.Fatal("oversized reflection accepted")
	}
}
func TestReviewAcrossYearAndLeapDay(t *testing.T) {
	d := testutil.NewMigratedDB(t)
	ctx := context.Background()
	store := repositories.New(d.Pool)
	c := testutil.SeedMinimalCurriculum(t, d.Pool)
	for _, day := range []int{1, 2, 3, 4, 5, 6, 7, 58, 59, 60, 361, 362, 363, 364, 365} {
		c.InsertDay(t, d.Pool, day)
	}
	id := testutil.CreateUser(t, d.Pool, "year@example.com")
	if _, err := d.Pool.Exec(ctx, `UPDATE users SET created_at='2027-12-30 00:00:00+00' WHERE id=$1`, id); err != nil {
		t.Fatal(err)
	}
	s := NewReviewService(store)
	s.now = func() time.Time { return time.Date(2028, 1, 2, 20, 0, 0, 0, time.UTC) } // Jan 3 IST
	v, err := s.View(ctx, id, "2027-12-27")
	if err != nil {
		t.Fatal(err)
	}
	if v.WeekEnd != "2028-01-02" || v.Missed != 8 || len(v.Backlog) != 8 {
		t.Fatalf("year boundary wrong: %+v", v)
	}
	if err := s.SetCatchup(ctx, id, "2027-12-31", models.TrackDSA, true); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Pool.Exec(ctx, `UPDATE users SET created_at='2028-02-28 00:00:00+00' WHERE id=$1`, id); err != nil {
		t.Fatal(err)
	}
	s.now = func() time.Time { return time.Date(2028, 3, 1, 12, 0, 0, 0, time.UTC) }
	v, err = s.View(ctx, id, "")
	if err != nil {
		t.Fatal(err)
	}
	leap := 0
	for _, item := range v.Backlog {
		if item.Date == "2028-02-29" {
			leap++
		}
	}
	if leap != 2 {
		t.Fatalf("leap day sessions=%d", leap)
	}
	if err := s.SetCatchup(ctx, id, "2028-02-29", models.TrackDSA, true); err != nil {
		t.Fatal(err)
	}
}
