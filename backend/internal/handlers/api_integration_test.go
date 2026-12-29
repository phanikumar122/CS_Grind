package handlers_test

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"csgrind/backend/internal/auth"
	"csgrind/backend/internal/handlers"
	"csgrind/backend/internal/repositories"
	"csgrind/backend/internal/services"
	"csgrind/backend/internal/testutil"
)

const (
	testOrigin   = "http://localhost:3000"
	testPassword = "correct-horse-battery-staple"
	testNow      = "2027-03-14T04:30:00Z" // 10:00 IST, day 73
)

type apiClient struct {
	t       *testing.T
	handler http.Handler
	cookies map[string]*http.Cookie
	origin  string
	remote  string
}

func newAPIClient(t *testing.T, handler http.Handler) *apiClient {
	return &apiClient{t: t, handler: handler, cookies: map[string]*http.Cookie{}, origin: testOrigin, remote: "192.0.2.10:4321"}
}

func (c *apiClient) do(method, path string, body any, opts ...func(*http.Request)) *httptest.ResponseRecorder {
	c.t.Helper()
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			c.t.Fatalf("marshal request: %v", err)
		}
		reader = bytes.NewReader(data)
	}
	req := httptest.NewRequest(method, path, reader)
	req.RemoteAddr = c.remote
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	unsafe := method == http.MethodPost || method == http.MethodPut || method == http.MethodPatch || method == http.MethodDelete
	if unsafe {
		req.Header.Set("Origin", c.origin)
		if csrf, ok := c.cookies[auth.CSRFCookieName]; ok {
			req.Header.Set(auth.CSRFHeaderName, csrf.Value)
		}
	}
	for _, cookie := range c.cookies {
		req.AddCookie(cookie)
	}
	for _, opt := range opts {
		opt(req)
	}
	rec := httptest.NewRecorder()
	c.handler.ServeHTTP(rec, req)
	for _, cookie := range rec.Result().Cookies() {
		if cookie.MaxAge < 0 || cookie.Value == "" {
			delete(c.cookies, cookie.Name)
			continue
		}
		c.cookies[cookie.Name] = cookie
	}
	return rec
}

func decodeJSON[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var out T
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode response %q: %v", rec.Body.String(), err)
	}
	return out
}

type errorEnvelope struct {
	Error struct {
		Code      string         `json:"code"`
		Message   string         `json:"message"`
		Details   map[string]any `json:"details"`
		RequestID string         `json:"request_id"`
	} `json:"error"`
}

func requireErrorCode(t *testing.T, rec *httptest.ResponseRecorder, status int, code string) errorEnvelope {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status = %d, want %d; body=%s", rec.Code, status, rec.Body.String())
	}
	env := decodeJSON[errorEnvelope](t, rec)
	if env.Error.Code != code {
		t.Fatalf("error code = %q, want %q; body=%s", env.Error.Code, code, rec.Body.String())
	}
	if env.Error.RequestID == "" {
		t.Error("error envelope missing request_id")
	}
	return env
}

func fixedNow() time.Time {
	t, _ := time.Parse(time.RFC3339, testNow)
	return t
}

func setupAPI(t *testing.T) (*testutil.DB, http.Handler, testutil.Curriculum) {
	t.Helper()
	testDB := testutil.NewMigratedDB(t)
	store := repositories.New(testDB.Pool)
	fixture := testutil.SeedMinimalCurriculum(t, testDB.Pool)
	fixture.InsertDay(t, testDB.Pool, 73)
	if _, err := testDB.Pool.Exec(t.Context(),
		`INSERT INTO motivational_quotes (day_of_year, quote) VALUES (73, 'Keep the promise.')`); err != nil {
		t.Fatalf("insert quote: %v", err)
	}
	clock := fixedNow
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := handlers.NewRouter(handlers.Deps{
		Logger:         logger,
		Health:         services.NewHealthService(store),
		Auth:           services.NewAuthService(store, time.Hour, services.WithAuthClock(clock)),
		Progress:       services.NewProgressService(store, services.WithProgressClock(clock)),
		Whiteboards:    services.NewWhiteboardService(store),
		Reminders:      services.NewReminderService(store),
		AllowedOrigins: []string{testOrigin},
		SessionTTL:     time.Hour,
		CookieSecure:   false,
	})
	return testDB, handler, fixture
}

func register(client *apiClient, email, displayName string, reminders bool) *httptest.ResponseRecorder {
	return client.do(http.MethodPost, "/api/v1/auth/register", map[string]any{
		"display_name": displayName, "email": email, "password": testPassword, "reminders_enabled": reminders,
	})
}

func TestAPIAuthCSRFAndProfile(t *testing.T) {
	_, router, _ := setupAPI(t)
	client := newAPIClient(t, router)

	// Unauthenticated access to a protected route.
	rec := client.do(http.MethodGet, "/api/v1/auth/me", nil)
	requireErrorCode(t, rec, http.StatusUnauthorized, "UNAUTHORIZED")

	// Missing Origin and disallowed Origin are rejected on unsafe public routes.
	rec = client.do(http.MethodPost, "/api/v1/auth/register", map[string]any{"email": "x@example.com"}, func(r *http.Request) {
		r.Header.Del("Origin")
	})
	requireErrorCode(t, rec, http.StatusForbidden, "ORIGIN_NOT_ALLOWED")

	rec = client.do(http.MethodPost, "/api/v1/auth/register", map[string]any{"email": "x@example.com"}, func(r *http.Request) {
		r.Header.Set("Origin", "https://evil.example")
	})
	requireErrorCode(t, rec, http.StatusForbidden, "ORIGIN_NOT_ALLOWED")

	// Register via allowed Origin sets both cookies correctly.
	rec = register(client, "asha@example.com", "Asha", true)
	if rec.Code != http.StatusCreated {
		t.Fatalf("register status = %d; body=%s", rec.Code, rec.Body.String())
	}
	sessionCookie, ok := client.cookies[auth.SessionCookieName]
	if !ok {
		t.Fatal("register did not set session cookie")
	}
	csrfCookie, ok := client.cookies[auth.CSRFCookieName]
	if !ok {
		t.Fatal("register did not set CSRF cookie")
	}
	if !sessionCookie.HttpOnly || sessionCookie.SameSite != http.SameSiteLaxMode || sessionCookie.Path != "/" {
		t.Fatalf("session cookie attributes = %+v", sessionCookie)
	}
	if csrfCookie.HttpOnly || csrfCookie.SameSite != http.SameSiteLaxMode {
		t.Fatalf("CSRF cookie attributes = %+v", csrfCookie)
	}

	rec = client.do(http.MethodGet, "/api/v1/auth/me", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("me status = %d; body=%s", rec.Code, rec.Body.String())
	}
	var me struct {
		User struct {
			Email       string `json:"email"`
			DisplayName string `json:"display_name"`
			Role        string `json:"role"`
		} `json:"user"`
	}
	me = decodeJSON[struct {
		User struct {
			Email       string `json:"email"`
			DisplayName string `json:"display_name"`
			Role        string `json:"role"`
		} `json:"user"`
	}](t, rec)
	if me.User.Email != "asha@example.com" || me.User.Role != "USER" {
		t.Fatalf("me = %+v", me.User)
	}

	// Missing CSRF header on an authenticated mutation is rejected.
	rec = client.do(http.MethodPatch, "/api/v1/users/me", map[string]any{"display_name": "Nope"}, func(r *http.Request) {
		r.Header.Del(auth.CSRFHeaderName)
	})
	requireErrorCode(t, rec, http.StatusForbidden, "CSRF_FAILED")

	// With CSRF, the profile update succeeds.
	rec = client.do(http.MethodPatch, "/api/v1/users/me", map[string]any{"display_name": "Asha Rao"})
	if rec.Code != http.StatusOK {
		t.Fatalf("profile update status = %d; body=%s", rec.Code, rec.Body.String())
	}

	// Registration opted into reminders; preference can be toggled.
	rec = client.do(http.MethodGet, "/api/v1/reminders/preferences", nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"enabled":true`) {
		t.Fatalf("reminder preference = %d %s", rec.Code, rec.Body.String())
	}
	rec = client.do(http.MethodPut, "/api/v1/reminders/preferences", map[string]any{"enabled": false})
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"enabled":false`) {
		t.Fatalf("reminder preference update = %d %s", rec.Code, rec.Body.String())
	}

	// Logout revokes the old token and clears cookies.
	oldSession := sessionCookie.Value
	rec = client.do(http.MethodPost, "/api/v1/auth/logout", nil)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("logout status = %d; body=%s", rec.Code, rec.Body.String())
	}
	if _, ok := client.cookies[auth.SessionCookieName]; ok {
		t.Fatal("logout did not clear session cookie")
	}
	replay := newAPIClient(t, router)
	replay.cookies[auth.SessionCookieName] = &http.Cookie{Name: auth.SessionCookieName, Value: oldSession}
	rec = replay.do(http.MethodGet, "/api/v1/auth/me", nil)
	requireErrorCode(t, rec, http.StatusUnauthorized, "UNAUTHORIZED")

	// Login: generic error then success.
	rec = client.do(http.MethodPost, "/api/v1/auth/login", map[string]any{"email": "asha@example.com", "password": "not-the-password"})
	requireErrorCode(t, rec, http.StatusUnauthorized, "INVALID_CREDENTIALS")
	rec = client.do(http.MethodPost, "/api/v1/auth/login", map[string]any{"email": "ASHA@example.com", "password": testPassword})
	if rec.Code != http.StatusOK {
		t.Fatalf("login status = %d; body=%s", rec.Code, rec.Body.String())
	}
	rec = client.do(http.MethodGet, "/api/v1/auth/me", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("me after login status = %d", rec.Code)
	}
}

type todayAPI struct {
	TodayIST string `json:"today_ist"`
	Program  struct {
		Phase     string `json:"phase"`
		DayNumber *int   `json:"day_number"`
	} `json:"program"`
	Tracks []struct {
		Track    string `json:"track"`
		Schedule *struct {
			Topic struct {
				Title string `json:"title"`
			} `json:"topic"`
			Subtopic struct {
				Title string `json:"title"`
			} `json:"subtopic"`
		} `json:"schedule"`
	} `json:"tracks"`
	Completion struct {
		DSACompleted  bool `json:"dsa_completed"`
		CoreCompleted bool `json:"core_completed"`
		DayCompleted  bool `json:"day_completed"`
	} `json:"completion"`
	Streak struct {
		Current int `json:"current"`
		Longest int `json:"longest"`
		Total   int `json:"total_completed_days"`
	} `json:"streak"`
	Progress struct {
		OverallPct    float64 `json:"overall_pct"`
		CompletedDays int     `json:"completed_days"`
	} `json:"progress"`
}

func TestAPIDashboardCompletionAndProgress(t *testing.T) {
	_, router, _ := setupAPI(t)
	client := newAPIClient(t, router)
	if rec := register(client, "grind@example.com", "Grinder", false); rec.Code != http.StatusCreated {
		t.Fatalf("register: %d %s", rec.Code, rec.Body.String())
	}

	rec := client.do(http.MethodGet, "/api/v1/dashboard/today", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("today status = %d; body=%s", rec.Code, rec.Body.String())
	}
	today := decodeJSON[todayAPI](t, rec)
	if today.TodayIST != "2027-03-14" || today.Program.Phase != "ACTIVE" || today.Program.DayNumber == nil || *today.Program.DayNumber != 73 {
		t.Fatalf("today program = %+v", today)
	}
	if len(today.Tracks) != 2 || today.Tracks[0].Schedule == nil || today.Tracks[1].Schedule == nil {
		t.Fatalf("tracks missing schedule: %+v", today.Tracks)
	}
	if today.Tracks[0].Schedule.Topic.Title != "Arrays" || today.Tracks[1].Schedule.Topic.Title != "Processes" {
		t.Fatalf("track topics = %+v", today.Tracks)
	}

	// Wrong day is rejected.
	rec = client.do(http.MethodPut, "/api/v1/completions/72", map[string]any{"dsa_completed": true})
	requireErrorCode(t, rec, http.StatusConflict, "COMPLETION_WINDOW_CLOSED")

	// Mark DSA only.
	rec = client.do(http.MethodPut, "/api/v1/completions/73", map[string]any{"dsa_completed": true})
	if rec.Code != http.StatusOK {
		t.Fatalf("mark DSA status = %d; body=%s", rec.Code, rec.Body.String())
	}
	view := decodeJSON[todayAPI](t, rec)
	if !view.Completion.DSACompleted || view.Completion.DayCompleted || view.Streak.Current != 0 {
		t.Fatalf("after DSA only: %+v", view)
	}

	// Missing CSRF is rejected on completion.
	rec = client.do(http.MethodPut, "/api/v1/completions/73", map[string]any{"core_completed": true}, func(r *http.Request) {
		r.Header.Del(auth.CSRFHeaderName)
	})
	requireErrorCode(t, rec, http.StatusForbidden, "CSRF_FAILED")

	// Mark Core CS -> day complete, streak starts.
	rec = client.do(http.MethodPut, "/api/v1/completions/73", map[string]any{"core_completed": true})
	if rec.Code != http.StatusOK {
		t.Fatalf("mark Core status = %d; body=%s", rec.Code, rec.Body.String())
	}
	view = decodeJSON[todayAPI](t, rec)
	if !view.Completion.DSACompleted || !view.Completion.CoreCompleted || !view.Completion.DayCompleted {
		t.Fatalf("day not complete: %+v", view.Completion)
	}
	if view.Streak.Current != 1 || view.Streak.Longest != 1 || view.Streak.Total != 1 {
		t.Fatalf("streak = %+v", view.Streak)
	}
	if view.Progress.OverallPct != 0.3 || view.Progress.CompletedDays != 1 {
		t.Fatalf("progress = %+v", view.Progress)
	}

	// Empty body and bad day number are validation errors.
	rec = client.do(http.MethodPut, "/api/v1/completions/73", map[string]any{})
	requireErrorCode(t, rec, http.StatusUnprocessableEntity, "VALIDATION_ERROR")
	rec = client.do(http.MethodPut, "/api/v1/completions/not-a-day", map[string]any{"dsa_completed": true})
	requireErrorCode(t, rec, http.StatusUnprocessableEntity, "VALIDATION_ERROR")

	// Progress endpoint.
	rec = client.do(http.MethodGet, "/api/v1/progress", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("progress status = %d; body=%s", rec.Code, rec.Body.String())
	}
	var progress struct {
		Streak struct {
			Current int `json:"current"`
			Longest int `json:"longest"`
		} `json:"streak"`
		Calendar []struct {
			DayNumber    int  `json:"day_number"`
			DayCompleted bool `json:"day_completed"`
			IsToday      bool `json:"is_today"`
		} `json:"calendar"`
	}
	progress = decodeJSON[struct {
		Streak struct {
			Current int `json:"current"`
			Longest int `json:"longest"`
		} `json:"streak"`
		Calendar []struct {
			DayNumber    int  `json:"day_number"`
			DayCompleted bool `json:"day_completed"`
			IsToday      bool `json:"is_today"`
		} `json:"calendar"`
	}](t, rec)
	if len(progress.Calendar) != 365 || progress.Streak.Current != 1 || !progress.Calendar[72].DayCompleted || !progress.Calendar[72].IsToday {
		t.Fatalf("progress payload invalid: streak=%+v day73=%+v", progress.Streak, progress.Calendar[72])
	}

	// Unauthenticated access is rejected.
	anon := newAPIClient(t, router)
	requireErrorCode(t, anon.do(http.MethodGet, "/api/v1/progress", nil), http.StatusUnauthorized, "UNAUTHORIZED")
	requireErrorCode(t, anon.do(http.MethodPut, "/api/v1/completions/73", map[string]any{"dsa_completed": true}), http.StatusUnauthorized, "UNAUTHORIZED")
}

func TestAPILanding(t *testing.T) {
	_, router, _ := setupAPI(t)
	client := newAPIClient(t, router)

	rec := client.do(http.MethodGet, "/api/v1/public/landing", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("landing status = %d; body=%s", rec.Code, rec.Body.String())
	}
	var landing struct {
		TodayIST string `json:"today_ist"`
		Program  struct {
			Phase           string  `json:"phase"`
			DayNumber       *int    `json:"day_number"`
			YearProgressPct float64 `json:"year_progress_pct"`
		} `json:"program"`
		Quote *struct {
			Text string `json:"text"`
		} `json:"quote"`
	}
	landing = decodeJSON[struct {
		TodayIST string `json:"today_ist"`
		Program  struct {
			Phase           string  `json:"phase"`
			DayNumber       *int    `json:"day_number"`
			YearProgressPct float64 `json:"year_progress_pct"`
		} `json:"program"`
		Quote *struct {
			Text string `json:"text"`
		} `json:"quote"`
	}](t, rec)
	if landing.TodayIST != "2027-03-14" || landing.Program.Phase != "ACTIVE" || landing.Program.DayNumber == nil || *landing.Program.DayNumber != 73 {
		t.Fatalf("landing = %+v", landing)
	}
	if landing.Quote == nil || landing.Quote.Text != "Keep the promise." {
		t.Fatalf("landing quote = %+v", landing.Quote)
	}

	requireErrorCode(t, client.do(http.MethodGet, "/api/v1/unknown", nil), http.StatusNotFound, "NOT_FOUND")
}

type whiteboardAPI struct {
	ID           string          `json:"id"`
	Title        string          `json:"title"`
	SubjectID    *string         `json:"subject_id"`
	TopicID      *string         `json:"topic_id"`
	SceneVersion int             `json:"scene_version"`
	Scene        json.RawMessage `json:"scene"`
}

func TestAPIWhiteboardsOwnershipAndVersioning(t *testing.T) {
	_, router, fixture := setupAPI(t)
	clientA := newAPIClient(t, router)
	if rec := register(clientA, "wb-a@example.com", "Painter A", false); rec.Code != http.StatusCreated {
		t.Fatalf("register A: %d %s", rec.Code, rec.Body.String())
	}

	rec := clientA.do(http.MethodPost, "/api/v1/whiteboards", map[string]any{
		"title": "Heap notes", "topic_id": fixture.DSATopic.String(),
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create whiteboard status = %d; body=%s", rec.Code, rec.Body.String())
	}
	board := decodeJSON[whiteboardAPI](t, rec)
	if board.ID == "" || board.SceneVersion != 1 || board.SubjectID == nil || *board.SubjectID != fixture.DSASubject.String() {
		t.Fatalf("created board = %+v", board)
	}

	rec = clientA.do(http.MethodGet, "/api/v1/whiteboards", nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"Heap notes"`) {
		t.Fatalf("list whiteboards = %d %s", rec.Code, rec.Body.String())
	}
	rec = clientA.do(http.MethodGet, "/api/v1/whiteboards/options", nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Data Structures") || !strings.Contains(rec.Body.String(), "Operating Systems") {
		t.Fatalf("options = %d %s", rec.Code, rec.Body.String())
	}

	scene := map[string]any{
		"type": "excalidraw", "version": 2,
		"elements": []map[string]any{{"id": "e1", "type": "text", "text": "heap", "link": "https://example.com/heap"}},
		"appState": map[string]any{"viewBackgroundColor": "#ffffff", "collaborators": map[string]any{}},
		"files":    map[string]any{},
	}
	rec = clientA.do(http.MethodPut, "/api/v1/whiteboards/"+board.ID, map[string]any{
		"title": "Heap notes v2", "topic_id": fixture.DSATopic.String(), "subtopic_id": fixture.DSASubtopic.String(),
		"scene": scene, "expected_version": 1,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("update whiteboard status = %d; body=%s", rec.Code, rec.Body.String())
	}
	updated := decodeJSON[whiteboardAPI](t, rec)
	if updated.SceneVersion != 2 || updated.Title != "Heap notes v2" || strings.Contains(string(updated.Scene), "collaborators") {
		t.Fatalf("updated board = %+v scene=%s", updated, updated.Scene)
	}

	// Stale version conflict.
	rec = clientA.do(http.MethodPut, "/api/v1/whiteboards/"+board.ID, map[string]any{
		"title": "stale", "scene": scene, "expected_version": 1,
	})
	env := requireErrorCode(t, rec, http.StatusConflict, "WHITEBOARD_VERSION_CONFLICT")
	if env.Error.Details["current_version"] != float64(2) {
		t.Fatalf("conflict details = %+v", env.Error.Details)
	}

	// Invalid scene link is a 422 and leaves the row unchanged.
	badScene := map[string]any{"elements": []map[string]any{{"id": "e2", "link": "javascript:alert(1)"}}}
	rec = clientA.do(http.MethodPut, "/api/v1/whiteboards/"+board.ID, map[string]any{
		"title": "bad", "scene": badScene, "expected_version": 2,
	})
	requireErrorCode(t, rec, http.StatusUnprocessableEntity, "VALIDATION_ERROR")

	// Another user cannot read, update, or delete the board.
	clientB := newAPIClient(t, router)
	if rec := register(clientB, "wb-b@example.com", "Painter B", false); rec.Code != http.StatusCreated {
		t.Fatalf("register B: %d %s", rec.Code, rec.Body.String())
	}
	requireErrorCode(t, clientB.do(http.MethodGet, "/api/v1/whiteboards/"+board.ID, nil), http.StatusNotFound, "NOT_FOUND")
	rec = clientB.do(http.MethodGet, "/api/v1/whiteboards", nil)
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), "Heap notes") {
		t.Fatalf("user B list leaked user A's board: %d %s", rec.Code, rec.Body.String())
	}
	requireErrorCode(t, clientB.do(http.MethodDelete, "/api/v1/whiteboards/"+board.ID, nil), http.StatusNotFound, "NOT_FOUND")

	// Owner deletes.
	rec = clientA.do(http.MethodDelete, "/api/v1/whiteboards/"+board.ID, nil)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete status = %d; body=%s", rec.Code, rec.Body.String())
	}
	requireErrorCode(t, clientA.do(http.MethodGet, "/api/v1/whiteboards/"+board.ID, nil), http.StatusNotFound, "NOT_FOUND")
}

func TestAPIRateLimits(t *testing.T) {
	_, router, _ := setupAPI(t)

	// Registration: 5/hour per IP. Invalid bodies still consume the limit.
	client := newAPIClient(t, router)
	client.remote = "198.51.100.7:9999"
	for i := 0; i < 5; i++ {
		rec := client.do(http.MethodPost, "/api/v1/auth/register", map[string]any{})
		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("attempt %d status = %d, want 422; body=%s", i+1, rec.Code, rec.Body.String())
		}
	}
	rec := client.do(http.MethodPost, "/api/v1/auth/register", map[string]any{})
	requireErrorCode(t, rec, http.StatusTooManyRequests, "RATE_LIMITED")

	// Login: 10/15min per IP+email.
	loginClient := newAPIClient(t, router)
	loginClient.remote = "198.51.100.8:9999"
	for i := 0; i < 10; i++ {
		rec := loginClient.do(http.MethodPost, "/api/v1/auth/login", map[string]any{"email": "nobody@example.com", "password": "wrong-password-123"})
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("login attempt %d status = %d, want 401; body=%s", i+1, rec.Code, rec.Body.String())
		}
	}
	rec = loginClient.do(http.MethodPost, "/api/v1/auth/login", map[string]any{"email": "nobody@example.com", "password": "wrong-password-123"})
	requireErrorCode(t, rec, http.StatusTooManyRequests, "RATE_LIMITED")
}

func TestAPIRoadmap(t *testing.T) {
	_, router, _ := setupAPI(t)
	client := newAPIClient(t, router)

	anon := newAPIClient(t, router)
	requireErrorCode(t, anon.do(http.MethodGet, "/api/v1/roadmap", nil), http.StatusUnauthorized, "UNAUTHORIZED")

	if rec := register(client, "roadmap@example.com", "Roadmap Reader", false); rec.Code != http.StatusCreated {
		t.Fatalf("register: %d %s", rec.Code, rec.Body.String())
	}
	rec := client.do(http.MethodGet, "/api/v1/roadmap", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("roadmap status = %d; body=%s", rec.Code, rec.Body.String())
	}
	var payload struct {
		TodayIST string `json:"today_ist"`
		Days     []struct {
			DayNumber int    `json:"day_number"`
			Date      string `json:"date"`
			DSA       *struct {
				SubjectCode   string `json:"subject_code"`
				SubtopicTitle string `json:"subtopic_title"`
			} `json:"dsa"`
			Core *struct {
				SubjectCode   string `json:"subject_code"`
				SubtopicTitle string `json:"subtopic_title"`
			} `json:"core"`
		} `json:"days"`
	}
	payload = decodeJSON[struct {
		TodayIST string `json:"today_ist"`
		Days     []struct {
			DayNumber int    `json:"day_number"`
			Date      string `json:"date"`
			DSA       *struct {
				SubjectCode   string `json:"subject_code"`
				SubtopicTitle string `json:"subtopic_title"`
			} `json:"dsa"`
			Core *struct {
				SubjectCode   string `json:"subject_code"`
				SubtopicTitle string `json:"subtopic_title"`
			} `json:"core"`
		} `json:"days"`
	}](t, rec)
	if payload.TodayIST != "2027-03-14" || len(payload.Days) != 1 {
		t.Fatalf("roadmap payload = %+v", payload)
	}
	day := payload.Days[0]
	if day.DayNumber != 73 || day.Date != "2027-03-14" || day.DSA == nil || day.Core == nil {
		t.Fatalf("roadmap day = %+v", day)
	}
	if day.DSA.SubtopicTitle != "Traversal" || day.Core.SubtopicTitle != "Scheduling" {
		t.Fatalf("roadmap titles = dsa %q core %q", day.DSA.SubtopicTitle, day.Core.SubtopicTitle)
	}
}
