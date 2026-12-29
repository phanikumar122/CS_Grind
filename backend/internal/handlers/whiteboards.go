package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"csgrind/backend/internal/apperr"
	"csgrind/backend/internal/auth"
	"csgrind/backend/internal/httpx"
	"csgrind/backend/internal/models"
	"csgrind/backend/internal/services"
)

type whiteboardSummaryDTO struct {
	ID            string    `json:"id"`
	Title         string    `json:"title"`
	SubjectID     *string   `json:"subject_id"`
	TopicID       *string   `json:"topic_id"`
	SubtopicID    *string   `json:"subtopic_id"`
	SubjectName   *string   `json:"subject_name"`
	TopicTitle    *string   `json:"topic_title"`
	SubtopicTitle *string   `json:"subtopic_title"`
	SceneVersion  int       `json:"scene_version"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type whiteboardDTO struct {
	whiteboardSummaryDTO
	Scene json.RawMessage `json:"scene"`
}

type whiteboardListResponse struct {
	Items []whiteboardSummaryDTO `json:"items"`
}

type createWhiteboardRequest struct {
	Title      string  `json:"title"`
	SubjectID  *string `json:"subject_id"`
	TopicID    *string `json:"topic_id"`
	SubtopicID *string `json:"subtopic_id"`
}

type updateWhiteboardRequest struct {
	Title           string          `json:"title"`
	SubjectID       *string         `json:"subject_id"`
	TopicID         *string         `json:"topic_id"`
	SubtopicID      *string         `json:"subtopic_id"`
	Scene           json.RawMessage `json:"scene"`
	ExpectedVersion int             `json:"expected_version"`
}

type subtopicOptionDTO struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Slug  string `json:"slug"`
}

type topicOptionDTO struct {
	ID        string              `json:"id"`
	Title     string              `json:"title"`
	Slug      string              `json:"slug"`
	Subtopics []subtopicOptionDTO `json:"subtopics"`
}

type subjectOptionDTO struct {
	ID     string           `json:"id"`
	Track  string           `json:"track"`
	Code   string           `json:"code"`
	Name   string           `json:"name"`
	Slug   string           `json:"slug"`
	Topics []topicOptionDTO `json:"topics"`
}

type whiteboardOptionsResponse struct {
	Subjects []subjectOptionDTO `json:"subjects"`
}

// WhiteboardHandler exposes Excalidraw whiteboard CRUD endpoints.
type WhiteboardHandler struct {
	svc    *services.WhiteboardService
	logger *slog.Logger
}

// NewWhiteboardHandler creates a WhiteboardHandler.
func NewWhiteboardHandler(svc *services.WhiteboardService, logger *slog.Logger) *WhiteboardHandler {
	if logger == nil {
		logger = slog.Default()
	}
	return &WhiteboardHandler{svc: svc, logger: logger}
}

func uuidStringPtr(id *uuid.UUID) *string {
	if id == nil {
		return nil
	}
	s := id.String()
	return &s
}

func toWhiteboardSummaryDTO(b models.WhiteboardSummary) whiteboardSummaryDTO {
	return whiteboardSummaryDTO{
		ID:            b.ID.String(),
		Title:         b.Title,
		SubjectID:     uuidStringPtr(b.SubjectID),
		TopicID:       uuidStringPtr(b.TopicID),
		SubtopicID:    uuidStringPtr(b.SubtopicID),
		SubjectName:   b.SubjectName,
		TopicTitle:    b.TopicTitle,
		SubtopicTitle: b.SubtopicTitle,
		SceneVersion:  b.SceneVersion,
		CreatedAt:     b.CreatedAt,
		UpdatedAt:     b.UpdatedAt,
	}
}

func toWhiteboardDTO(b models.Whiteboard) whiteboardDTO {
	scene := json.RawMessage(b.Scene)
	if len(scene) == 0 {
		scene = json.RawMessage(`{"type":"excalidraw","version":2,"elements":[],"appState":{},"files":{}}`)
	}
	return whiteboardDTO{
		whiteboardSummaryDTO: whiteboardSummaryDTO{
			ID:            b.ID.String(),
			Title:         b.Title,
			SubjectID:     uuidStringPtr(b.SubjectID),
			TopicID:       uuidStringPtr(b.TopicID),
			SubtopicID:    uuidStringPtr(b.SubtopicID),
			SubjectName:   b.SubjectName,
			TopicTitle:    b.TopicTitle,
			SubtopicTitle: b.SubtopicTitle,
			SceneVersion:  b.SceneVersion,
			CreatedAt:     b.CreatedAt,
			UpdatedAt:     b.UpdatedAt,
		},
		Scene: scene,
	}
}

func parseOptionalUUIDField(raw *string, field string, fields map[string]string) *uuid.UUID {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil
	}
	parsed, err := uuid.Parse(strings.TrimSpace(*raw))
	if err != nil {
		fields[field] = "must be a valid UUID"
		return nil
	}
	return &parsed
}

func (h *WhiteboardHandler) principal(r *http.Request) (auth.Principal, bool) {
	return auth.PrincipalFromContext(r.Context())
}

// List returns the authenticated user's whiteboards.
func (h *WhiteboardHandler) List(w http.ResponseWriter, r *http.Request) {
	principal, ok := h.principal(r)
	if !ok {
		httpx.WriteServiceError(h.logger, w, r, apperr.Unauthorized("Sign in to continue."))
		return
	}
	subjectRaw := r.URL.Query().Get("subject_id")
	topicRaw := r.URL.Query().Get("topic_id")
	fields := map[string]string{}
	subjectID := parseOptionalUUIDField(&subjectRaw, "subject_id", fields)
	topicID := parseOptionalUUIDField(&topicRaw, "topic_id", fields)
	if len(fields) > 0 {
		httpx.WriteServiceError(h.logger, w, r, apperr.Validation(fields))
		return
	}
	items, err := h.svc.List(r.Context(), principal.User.ID, services.ListWhiteboardsInput{
		SubjectID: subjectID,
		TopicID:   topicID,
		Search:    r.URL.Query().Get("q"),
	})
	if err != nil {
		httpx.WriteServiceError(h.logger, w, r, err)
		return
	}
	resp := whiteboardListResponse{Items: make([]whiteboardSummaryDTO, 0, len(items))}
	for _, item := range items {
		resp.Items = append(resp.Items, toWhiteboardSummaryDTO(item))
	}
	httpx.WriteJSON(w, http.StatusOK, resp)
}

// Options returns the curriculum tree for association pickers.
func (h *WhiteboardHandler) Options(w http.ResponseWriter, r *http.Request) {
	subjects, err := h.svc.Options(r.Context())
	if err != nil {
		httpx.WriteServiceError(h.logger, w, r, err)
		return
	}
	resp := whiteboardOptionsResponse{Subjects: make([]subjectOptionDTO, 0, len(subjects))}
	for _, sub := range subjects {
		sd := subjectOptionDTO{
			ID: sub.ID.String(), Track: string(sub.Track), Code: sub.Code, Name: sub.Name, Slug: sub.Slug,
			Topics: make([]topicOptionDTO, 0, len(sub.Topics)),
		}
		for _, topic := range sub.Topics {
			td := topicOptionDTO{
				ID: topic.ID.String(), Title: topic.Title, Slug: topic.Slug,
				Subtopics: make([]subtopicOptionDTO, 0, len(topic.Subtopics)),
			}
			for _, st := range topic.Subtopics {
				td.Subtopics = append(td.Subtopics, subtopicOptionDTO{ID: st.ID.String(), Title: st.Title, Slug: st.Slug})
			}
			sd.Topics = append(sd.Topics, td)
		}
		resp.Subjects = append(resp.Subjects, sd)
	}
	httpx.WriteJSON(w, http.StatusOK, resp)
}

// Create creates an empty whiteboard.
func (h *WhiteboardHandler) Create(w http.ResponseWriter, r *http.Request) {
	principal, ok := h.principal(r)
	if !ok {
		httpx.WriteServiceError(h.logger, w, r, apperr.Unauthorized("Sign in to continue."))
		return
	}
	req, err := httpx.DecodeJSON[createWhiteboardRequest](w, r, httpx.DefaultMaxBodyBytes)
	if err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, apperr.CodeBadRequest, "Invalid request body.", nil)
		return
	}
	fields := map[string]string{}
	subjectID := parseOptionalUUIDField(req.SubjectID, "subject_id", fields)
	topicID := parseOptionalUUIDField(req.TopicID, "topic_id", fields)
	subtopicID := parseOptionalUUIDField(req.SubtopicID, "subtopic_id", fields)
	if len(fields) > 0 {
		httpx.WriteServiceError(h.logger, w, r, apperr.Validation(fields))
		return
	}
	board, err := h.svc.Create(r.Context(), principal.User.ID, services.CreateWhiteboardInput{
		Title: req.Title, SubjectID: subjectID, TopicID: topicID, SubtopicID: subtopicID,
	})
	if err != nil {
		httpx.WriteServiceError(h.logger, w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, toWhiteboardDTO(board))
}

func (h *WhiteboardHandler) boardID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteServiceError(h.logger, w, r, apperr.NotFound("Whiteboard not found."))
		return uuid.Nil, false
	}
	return id, true
}

// Get returns one owned whiteboard with its scene.
func (h *WhiteboardHandler) Get(w http.ResponseWriter, r *http.Request) {
	principal, ok := h.principal(r)
	if !ok {
		httpx.WriteServiceError(h.logger, w, r, apperr.Unauthorized("Sign in to continue."))
		return
	}
	id, ok := h.boardID(w, r)
	if !ok {
		return
	}
	board, err := h.svc.Get(r.Context(), principal.User.ID, id)
	if err != nil {
		httpx.WriteServiceError(h.logger, w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, toWhiteboardDTO(board))
}

// Update replaces title, associations, and scene with optimistic concurrency.
func (h *WhiteboardHandler) Update(w http.ResponseWriter, r *http.Request) {
	principal, ok := h.principal(r)
	if !ok {
		httpx.WriteServiceError(h.logger, w, r, apperr.Unauthorized("Sign in to continue."))
		return
	}
	id, ok := h.boardID(w, r)
	if !ok {
		return
	}
	req, err := httpx.DecodeJSON[updateWhiteboardRequest](w, r, httpx.WhiteboardMaxBodyBytes)
	if err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, apperr.CodeBadRequest, "Invalid request body.", nil)
		return
	}
	fields := map[string]string{}
	subjectID := parseOptionalUUIDField(req.SubjectID, "subject_id", fields)
	topicID := parseOptionalUUIDField(req.TopicID, "topic_id", fields)
	subtopicID := parseOptionalUUIDField(req.SubtopicID, "subtopic_id", fields)
	if len(fields) > 0 {
		httpx.WriteServiceError(h.logger, w, r, apperr.Validation(fields))
		return
	}
	board, err := h.svc.Update(r.Context(), principal.User.ID, id, services.UpdateWhiteboardInput{
		Title:           req.Title,
		SubjectID:       subjectID,
		TopicID:         topicID,
		SubtopicID:      subtopicID,
		Scene:           req.Scene,
		ExpectedVersion: req.ExpectedVersion,
	})
	if err != nil {
		httpx.WriteServiceError(h.logger, w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, toWhiteboardDTO(board))
}

// Delete removes an owned whiteboard.
func (h *WhiteboardHandler) Delete(w http.ResponseWriter, r *http.Request) {
	principal, ok := h.principal(r)
	if !ok {
		httpx.WriteServiceError(h.logger, w, r, apperr.Unauthorized("Sign in to continue."))
		return
	}
	id, ok := h.boardID(w, r)
	if !ok {
		return
	}
	if err := h.svc.Delete(r.Context(), principal.User.ID, id); err != nil {
		httpx.WriteServiceError(h.logger, w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
