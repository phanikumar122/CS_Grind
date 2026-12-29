package services

import (
	"context"
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"csgrind/backend/internal/apperr"
	"csgrind/backend/internal/calendar"
	"csgrind/backend/internal/models"
	"csgrind/backend/internal/repositories"
)

type ReviewService struct {
	store *repositories.Store
	now   func() time.Time
}

func NewReviewService(store *repositories.Store) *ReviewService {
	return &ReviewService{store: store, now: time.Now}
}
func WeekStart(date time.Time) time.Time { return date.AddDate(0, 0, -(int(date.Weekday())+6)%7) }

type ReviewResource struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}
type ReviewSession struct {
	Resources []ReviewResource `json:"resources"`
	Date      string           `json:"date"`
	Track     models.Track     `json:"track"`
	Title     string           `json:"title"`
	Topic     string           `json:"topic"`
	Minutes   *int16           `json:"minutes"`
	Status    string           `json:"status"`
}
type ReviewView struct {
	Today           string          `json:"today"`
	AccountStart    string          `json:"account_start"`
	WeekStart       string          `json:"week_start"`
	WeekEnd         string          `json:"week_end"`
	PreviousWeek    *string         `json:"previous_week"`
	NextWeek        *string         `json:"next_week"`
	Reflection      string          `json:"reflection"`
	Sessions        []ReviewSession `json:"sessions"`
	Backlog         []ReviewSession `json:"backlog"`
	Upcoming        []ReviewSession `json:"upcoming"`
	Completed       int             `json:"completed"`
	Missed          int             `json:"missed"`
	CaughtUp        int             `json:"caught_up"`
	Scheduled       int             `json:"scheduled"`
	UpcomingMinutes int             `json:"upcoming_minutes"`
}

func (s *ReviewService) bounds(ctx context.Context, id uuid.UUID, rawWeek string) (models.User, time.Time, time.Time, time.Time, error) {
	u, err := s.store.Auth().GetUserByID(ctx, id)
	if err != nil {
		return u, time.Time{}, time.Time{}, time.Time{}, apperr.Internal(err)
	}
	today := calendar.TodayIST(s.now())
	start := calendar.TodayIST(u.CreatedAt)
	week := WeekStart(today)
	if rawWeek != "" {
		week, err = time.Parse(time.DateOnly, rawWeek)
		if err != nil || week.Weekday() != time.Monday || week.Before(WeekStart(start)) || week.After(WeekStart(today)) {
			return u, start, today, week, apperr.BadRequest("Choose a Monday between your first study week and the current week.")
		}
	}
	return u, start, today, week, nil
}
func (s *ReviewService) View(ctx context.Context, id uuid.UUID, rawWeek string) (ReviewView, error) {
	_, start, today, week, err := s.bounds(ctx, id, rawWeek)
	if err != nil {
		return ReviewView{}, err
	}
	v := ReviewView{Today: today.Format(time.DateOnly), AccountStart: start.Format(time.DateOnly), WeekStart: week.Format(time.DateOnly), WeekEnd: week.AddDate(0, 0, 6).Format(time.DateOnly), Sessions: []ReviewSession{}, Backlog: []ReviewSession{}, Upcoming: []ReviewSession{}}
	if prev := week.AddDate(0, 0, -7); !prev.Before(WeekStart(start)) {
		x := prev.Format(time.DateOnly)
		v.PreviousWeek = &x
	}
	if next := week.AddDate(0, 0, 7); !next.After(WeekStart(today)) {
		x := next.Format(time.DateOnly)
		v.NextWeek = &x
	}
	v.Reflection, err = s.store.WeeklyReflection(ctx, id, week)
	if err != nil {
		return v, apperr.Internal(err)
	}
	catchups, err := s.store.ListCatchups(ctx, id)
	if err != nil {
		return v, apperr.Internal(err)
	}
	caught := map[string]bool{}
	for _, c := range catchups {
		caught[fmt.Sprint(c.Date.Format(time.DateOnly), "/", c.Track)] = true
	}
	nextStart := week.AddDate(0, 0, 7)
	end := week.AddDate(0, 0, 14)
	lastYear := today.Year()
	if end.AddDate(0, 0, -1).Year() > lastYear {
		lastYear = end.Year()
	}
	for year := start.Year(); year <= lastYear; year++ {
		days, err := s.store.Schedules().ListRoadmap(ctx, year)
		if err != nil {
			return v, apperr.Internal(err)
		}
		completed, err := s.store.Progress().ListCalendar(ctx, id, year)
		if err != nil {
			return v, apperr.Internal(err)
		}
		done := map[string]bool{}
		for _, c := range completed {
			date := c.ScheduleDate.Format(time.DateOnly)
			done[date+"/DSA"] = c.DSACompletedAt != nil
			done[date+"/CORE_CS"] = c.CoreCompletedAt != nil
		}
		for _, day := range days {
			date := day.ScheduledDate
			if date.Before(start) {
				continue
			}
			for _, entry := range []*models.RoadmapEntry{day.DSA, day.Core} {
				if entry == nil {
					continue
				}
				key := fmt.Sprint(date.Format(time.DateOnly), "/", entry.Track)
				item := ReviewSession{Date: date.Format(time.DateOnly), Track: entry.Track, Title: entry.SubtopicTitle, Topic: entry.TopicTitle, Minutes: entry.EstimatedMinutes, Status: "upcoming"}
				item.Resources = []ReviewResource{}
				for _, r := range entry.Resources {
					item.Resources = append(item.Resources, ReviewResource{r.Title, r.URL})
				}
				switch {
				case done[key]:
					item.Status = "completed"
				case date.Before(today) && caught[key]:
					item.Status = "caught_up"
				case date.Before(today):
					item.Status = "missed"
				case date.Equal(today):
					item.Status = "today"
				}
				if item.Status == "missed" || item.Status == "caught_up" {
					v.Backlog = append(v.Backlog, item)
				}
				if !date.Before(week) && date.Before(nextStart) {
					v.Sessions = append(v.Sessions, item)
					v.Scheduled++
					switch item.Status {
					case "completed":
						v.Completed++
					case "missed":
						v.Missed++
					case "caught_up":
						v.CaughtUp++
					}
				}
				if !date.Before(nextStart) && date.Before(end) {
					v.Upcoming = append(v.Upcoming, item)
					if item.Minutes != nil {
						v.UpcomingMinutes += int(*item.Minutes)
					}
				}
			}
		}
	}
	return v, nil
}
func (s *ReviewService) SetCatchup(ctx context.Context, id uuid.UUID, rawDate string, track models.Track, done bool) error {
	u, err := s.store.Auth().GetUserByID(ctx, id)
	if err != nil {
		return apperr.Internal(err)
	}
	date, err := time.Parse(time.DateOnly, rawDate)
	if err != nil || date.Before(calendar.TodayIST(u.CreatedAt)) || !date.Before(calendar.TodayIST(s.now())) {
		return apperr.BadRequest("Catch-up is available only for past sessions since you joined.")
	}
	if track != models.TrackDSA && track != models.TrackCoreCS {
		return apperr.Validation(map[string]string{"track": "Choose DSA or Core CS."})
	}
	entries, err := s.store.Schedules().GetForDate(ctx, date)
	if err != nil {
		return apperr.Internal(err)
	}
	exists := false
	for _, e := range entries {
		if e.Track == track {
			exists = true
		}
	}
	if !exists {
		return apperr.NotFound("No session is scheduled for this date and track.")
	}
	c, err := s.store.Progress().GetCompletion(ctx, id, date)
	if err != nil && !repositories.IsNoRows(err) {
		return apperr.Internal(err)
	}
	if (track == models.TrackDSA && c.DSACompletedAt != nil) || (track == models.TrackCoreCS && c.CoreCompletedAt != nil) {
		return apperr.BadRequest("This session was already completed on its scheduled day.")
	}
	if err := s.store.SetCatchup(ctx, id, date, track, done); err != nil {
		return apperr.Internal(err)
	}
	return nil
}
func (s *ReviewService) SaveReflection(ctx context.Context, id uuid.UUID, rawWeek, text string) error {
	if rawWeek == "" {
		return apperr.BadRequest("A week start date is required.")
	}
	_, _, _, week, err := s.bounds(ctx, id, rawWeek)
	if err != nil {
		return err
	}
	if utf8.RuneCountInString(text) > 4000 {
		return apperr.Validation(map[string]string{"reflection": "Keep your reflection within 4,000 characters."})
	}
	if err := s.store.SaveReflection(ctx, id, week, text); err != nil {
		return apperr.Internal(err)
	}
	return nil
}
