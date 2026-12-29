package handlers

import (
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"csgrind/backend/internal/apperr"
	"csgrind/backend/internal/auth"
	"csgrind/backend/internal/httpx"
	"csgrind/backend/internal/models"
	"csgrind/backend/internal/ratelimit"
	"csgrind/backend/internal/services"
)

type programDTO struct {
	Year             int     `json:"year"`
	StartDate        string  `json:"start_date"`
	EndDate          string  `json:"end_date"`
	Phase            string  `json:"phase"`
	DayNumber        *int    `json:"day_number"`
	DisplayDayNumber int     `json:"display_day_number"`
	DaysUntilStart   int     `json:"days_until_start"`
	TotalDays        int     `json:"total_days"`
	YearProgressPct  float64 `json:"year_progress_pct"`
	CanComplete      bool    `json:"can_complete"`
}

func toProgramDTO(p services.ProgramInfo) programDTO {
	return programDTO{
		Year: p.Year, StartDate: p.StartDate.Format(time.DateOnly), EndDate: p.EndDate.Format(time.DateOnly),
		Phase:            string(p.Phase),
		DayNumber:        p.DayNumber,
		DisplayDayNumber: p.DisplayDayNumber,
		DaysUntilStart:   p.DaysUntilStart,
		TotalDays:        p.TotalDays,
		YearProgressPct:  p.YearProgressPct,
		CanComplete:      p.CanComplete,
	}
}

type quoteDTO struct {
	Text   string  `json:"text"`
	Author *string `json:"author"`
}

type landingResponse struct {
	TodayIST string     `json:"today_ist"`
	Program  programDTO `json:"program"`
	Quote    *quoteDTO  `json:"quote"`
}

type subjectDTO struct {
	ID   string `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

type topicDTO struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	Difficulty  string `json:"difficulty"`
}

type subtopicDTO struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
}

type scheduleDTO struct {
	Subject            subjectDTO  `json:"subject"`
	Topic              topicDTO    `json:"topic"`
	Subtopic           subtopicDTO `json:"subtopic"`
	Difficulty         string      `json:"difficulty"`
	EstimatedMinutes   *int16      `json:"estimated_minutes"`
	LearningObjectives []string    `json:"learning_objectives"`
}

type resourceDTO struct {
	Provider    string     `json:"provider"`
	Kind        string     `json:"kind"`
	Author      string     `json:"author,omitempty"`
	Note        string     `json:"note,omitempty"`
	CheckedAt   *time.Time `json:"checked_at"`
	ID          string     `json:"id"`
	Title       string     `json:"title"`
	URL         string     `json:"url"`
	Description string     `json:"description"`
	Category    *string    `json:"category"`
}

type trackDayDTO struct {
	FocusResourceIDs []string      `json:"focus_resource_ids"`
	Track            string        `json:"track"`
	Schedule         *scheduleDTO  `json:"schedule"`
	Resources        []resourceDTO `json:"resources"`
}

type completionDTO struct {
	DSACompleted    bool       `json:"dsa_completed"`
	CoreCompleted   bool       `json:"core_completed"`
	DayCompleted    bool       `json:"day_completed"`
	DSACompletedAt  *time.Time `json:"dsa_completed_at"`
	CoreCompletedAt *time.Time `json:"core_completed_at"`
	CompletedAt     *time.Time `json:"completed_at"`
}

type streakDTO struct {
	Current            int     `json:"current"`
	Longest            int     `json:"longest"`
	TotalCompletedDays int     `json:"total_completed_days"`
	LastCompletedDate  *string `json:"last_completed_date"`
}

type progressDTO struct {
	OverallPct          float64 `json:"overall_pct"`
	DSAPct              float64 `json:"dsa_pct"`
	CoreCSPct           float64 `json:"core_cs_pct"`
	CompletedDays       int     `json:"completed_days"`
	DSACompletedDays    int     `json:"dsa_completed_days"`
	CoreCSCompletedDays int     `json:"core_cs_completed_days"`
	TotalDays           int     `json:"total_days"`
}

type todayResponse struct {
	TodayIST   string        `json:"today_ist"`
	Program    programDTO    `json:"program"`
	Tracks     []trackDayDTO `json:"tracks"`
	Completion completionDTO `json:"completion"`
	Streak     streakDTO     `json:"streak"`
	Progress   progressDTO   `json:"progress"`
}

type calendarDayDTO struct {
	Date          string `json:"date"`
	DayNumber     int    `json:"day_number"`
	DSACompleted  bool   `json:"dsa_completed"`
	CoreCompleted bool   `json:"core_completed"`
	DayCompleted  bool   `json:"day_completed"`
	IsToday       bool   `json:"is_today"`
	IsFuture      bool   `json:"is_future"`
}

type progressResponse struct {
	TodayIST string           `json:"today_ist"`
	Program  programDTO       `json:"program"`
	Streak   streakDTO        `json:"streak"`
	Progress progressDTO      `json:"progress"`
	Calendar []calendarDayDTO `json:"calendar"`
}

type setCompletionRequest struct {
	DSACompleted  *bool `json:"dsa_completed"`
	CoreCompleted *bool `json:"core_completed"`
}

// ProgressHandler exposes landing, dashboard, completion, and progress endpoints.
type ProgressHandler struct {
	svc               *services.ProgressService
	logger            *slog.Logger
	completionLimiter *ratelimit.Limiter
}

// NewProgressHandler creates a ProgressHandler.
func NewProgressHandler(svc *services.ProgressService, logger *slog.Logger) *ProgressHandler {
	if logger == nil {
		logger = slog.Default()
	}
	return &ProgressHandler{
		svc:               svc,
		logger:            logger,
		completionLimiter: ratelimit.New(60, time.Minute),
	}
}

func mergeObjectives(primary, secondary []string) []string {
	out := make([]string, 0, len(primary)+len(secondary))
	seen := make(map[string]struct{}, len(primary)+len(secondary))
	for _, list := range [][]string{primary, secondary} {
		for _, objective := range list {
			trimmed := strings.TrimSpace(objective)
			if trimmed == "" {
				continue
			}
			if _, ok := seen[trimmed]; ok {
				continue
			}
			seen[trimmed] = struct{}{}
			out = append(out, trimmed)
		}
	}
	return out
}

func toScheduleDTO(e models.ScheduleEntry) scheduleDTO {
	return scheduleDTO{
		Subject: subjectDTO{ID: e.SubjectID.String(), Code: e.SubjectCode, Name: e.SubjectName},
		Topic: topicDTO{
			ID:          e.TopicID.String(),
			Title:       e.TopicTitle,
			Slug:        e.TopicSlug,
			Description: e.TopicDescription,
			Difficulty:  string(e.TopicDifficulty),
		},
		Subtopic: subtopicDTO{
			ID:          e.SubtopicID.String(),
			Title:       e.SubtopicTitle,
			Slug:        e.SubtopicSlug,
			Description: e.SubtopicDescription,
		},
		Difficulty:         string(e.EffectiveDifficulty()),
		EstimatedMinutes:   e.EffectiveEstimatedMinutes(),
		LearningObjectives: mergeObjectives(e.SubtopicObjectives, e.TopicObjectives),
	}
}

func toStreakDTO(s services.StreakInfo) streakDTO {
	dto := streakDTO{Current: s.Current, Longest: s.Longest, TotalCompletedDays: s.TotalCompletedDays}
	if s.LastCompletedDate != nil {
		formatted := s.LastCompletedDate.Format(time.DateOnly)
		dto.LastCompletedDate = &formatted
	}
	return dto
}

func toProgressDTO(p services.ProgressInfo) progressDTO {
	return progressDTO{
		OverallPct:          p.OverallPct,
		DSAPct:              p.DSAPct,
		CoreCSPct:           p.CoreCSPct,
		CompletedDays:       p.CompletedDays,
		DSACompletedDays:    p.DSACompletedDays,
		CoreCSCompletedDays: p.CoreCSCompletedDays,
		TotalDays:           p.TotalDays,
	}
}

func toTodayResponse(v services.TodayView) todayResponse {
	resp := todayResponse{
		TodayIST: v.TodayIST.Format(time.DateOnly),
		Program:  toProgramDTO(v.Program),
		Tracks:   make([]trackDayDTO, 0, len(v.Tracks)),
		Completion: completionDTO{
			DSACompleted:    v.Completion.DSACompleted,
			CoreCompleted:   v.Completion.CoreCompleted,
			DayCompleted:    v.Completion.DayCompleted,
			DSACompletedAt:  v.Completion.DSACompletedAt,
			CoreCompletedAt: v.Completion.CoreCompletedAt,
			CompletedAt:     v.Completion.CompletedAt,
		},
		Streak:   toStreakDTO(v.Streak),
		Progress: toProgressDTO(v.Progress),
	}
	for _, tr := range v.Tracks {
		dto := trackDayDTO{Track: string(tr.Track), Resources: make([]resourceDTO, 0, len(tr.Resources)), FocusResourceIDs: make([]string, 0)}
		if tr.Schedule != nil {
			s := toScheduleDTO(*tr.Schedule)
			dto.Schedule = &s
		}
		for _, r := range tr.Resources {
			dto.Resources = append(dto.Resources, toResourceDTO(r))
			if r.Scope == "subtopic" {
				dto.FocusResourceIDs = append(dto.FocusResourceIDs, r.ID.String())
			}
		}
		resp.Tracks = append(resp.Tracks, dto)
	}
	return resp
}

// Landing is public and returns the date, program phase, and daily quote.
func (h *ProgressHandler) Landing(w http.ResponseWriter, r *http.Request) {
	view, err := h.svc.Landing(r.Context())
	if err != nil {
		httpx.WriteServiceError(h.logger, w, r, err)
		return
	}
	resp := landingResponse{
		TodayIST: view.TodayIST.Format(time.DateOnly),
		Program:  toProgramDTO(view.Program),
	}
	if view.Quote != nil {
		resp.Quote = &quoteDTO{Text: view.Quote.Text, Author: view.Quote.Author}
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.WriteJSON(w, http.StatusOK, resp)
}

// Today returns the authenticated user's dashboard payload.
func (h *ProgressHandler) Today(w http.ResponseWriter, r *http.Request) {
	principal, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteServiceError(h.logger, w, r, apperr.Unauthorized("Sign in to continue."))
		return
	}
	view, err := h.svc.Today(r.Context(), principal.User.ID)
	if err != nil {
		httpx.WriteServiceError(h.logger, w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.WriteJSON(w, http.StatusOK, toTodayResponse(view))
}

// SetCompletion updates today's DSA and/or Core CS completion state.
func (h *ProgressHandler) SetCompletion(w http.ResponseWriter, r *http.Request) {
	principal, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteServiceError(h.logger, w, r, apperr.Unauthorized("Sign in to continue."))
		return
	}
	if !h.completionLimiter.Allow(principal.User.ID.String()) {
		httpx.WriteServiceError(h.logger, w, r, apperr.RateLimited("Too many completion updates. Please slow down and try again shortly."))
		return
	}
	dayNumber, err := strconv.Atoi(chi.URLParam(r, "dayNumber"))
	if err != nil {
		httpx.WriteServiceError(h.logger, w, r, apperr.Validation(map[string]string{"day_number": "day number must be an integer"}))
		return
	}
	req, err := httpx.DecodeJSON[setCompletionRequest](w, r, httpx.DefaultMaxBodyBytes)
	if err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, apperr.CodeBadRequest, "Invalid request body.", nil)
		return
	}
	view, err := h.svc.SetCompletion(r.Context(), principal.User.ID, dayNumber, req.DSACompleted, req.CoreCompleted)
	if err != nil {
		httpx.WriteServiceError(h.logger, w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.WriteJSON(w, http.StatusOK, toTodayResponse(view))
}

// Progress returns aggregates and the 365-day activity calendar.
func (h *ProgressHandler) Progress(w http.ResponseWriter, r *http.Request) {
	principal, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteServiceError(h.logger, w, r, apperr.Unauthorized("Sign in to continue."))
		return
	}
	view, err := h.svc.Progress(r.Context(), principal.User.ID)
	if err != nil {
		httpx.WriteServiceError(h.logger, w, r, err)
		return
	}
	resp := progressResponse{
		TodayIST: view.TodayIST.Format(time.DateOnly),
		Program:  toProgramDTO(view.Program),
		Streak:   toStreakDTO(view.Streak),
		Progress: toProgressDTO(view.Progress),
		Calendar: make([]calendarDayDTO, 0, len(view.Calendar)),
	}
	for _, day := range view.Calendar {
		resp.Calendar = append(resp.Calendar, calendarDayDTO{
			Date:          day.Date.Format(time.DateOnly),
			DayNumber:     day.DayNumber,
			DSACompleted:  day.DSACompleted,
			CoreCompleted: day.CoreCompleted,
			DayCompleted:  day.DayCompleted,
			IsToday:       day.IsToday,
			IsFuture:      day.IsFuture,
		})
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.WriteJSON(w, http.StatusOK, resp)
}

func toResourceDTO(r models.ResourceSummary) resourceDTO {
	return resourceDTO{ID: r.ID.String(), Title: r.Title, URL: r.URL, Description: r.Description, Category: r.Category, Provider: r.Provider, Kind: r.Kind, Author: r.Author, Note: r.Note, CheckedAt: r.CheckedAt}
}
