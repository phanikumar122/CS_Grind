package handlers

import (
	"net/http"
	"time"

	"csgrind/backend/internal/apperr"
	"csgrind/backend/internal/auth"
	"csgrind/backend/internal/httpx"
	"csgrind/backend/internal/models"
)

type roadmapEntryDTO struct {
	ResourceIDs      []string `json:"resource_ids"`
	FocusResourceIDs []string `json:"focus_resource_ids"`
	SubjectCode      string   `json:"subject_code"`
	SubjectName      string   `json:"subject_name"`
	TopicTitle       string   `json:"topic_title"`
	SubtopicTitle    string   `json:"subtopic_title"`
	Difficulty       string   `json:"difficulty"`
	EstimatedMinutes *int16   `json:"estimated_minutes"`
}

type roadmapDayDTO struct {
	DayNumber int              `json:"day_number"`
	Date      string           `json:"date"`
	DSA       *roadmapEntryDTO `json:"dsa"`
	Core      *roadmapEntryDTO `json:"core"`
}

type roadmapResponse struct {
	Resources []resourceDTO   `json:"resources"`
	TodayIST  string          `json:"today_ist"`
	Program   programDTO      `json:"program"`
	Days      []roadmapDayDTO `json:"days"`
}

func toRoadmapEntryDTO(entry *models.RoadmapEntry) *roadmapEntryDTO {
	if entry == nil {
		return nil
	}
	ids := make([]string, 0, len(entry.Resources))
	focus := make([]string, 0)
	for _, r := range entry.Resources {
		ids = append(ids, r.ID.String())
		if r.Scope == "subtopic" {
			focus = append(focus, r.ID.String())
		}
	}
	return &roadmapEntryDTO{
		ResourceIDs: ids, FocusResourceIDs: focus,
		SubjectCode:      entry.SubjectCode,
		SubjectName:      entry.SubjectName,
		TopicTitle:       entry.TopicTitle,
		SubtopicTitle:    entry.SubtopicTitle,
		Difficulty:       string(entry.Difficulty),
		EstimatedMinutes: entry.EstimatedMinutes,
	}
}

// Roadmap returns the complete scheduled year for the roadmap page.
func (h *ProgressHandler) Roadmap(w http.ResponseWriter, r *http.Request) {
	if _, ok := auth.PrincipalFromContext(r.Context()); !ok {
		httpx.WriteServiceError(h.logger, w, r, apperr.Unauthorized("Sign in to continue."))
		return
	}
	view, err := h.svc.Roadmap(r.Context())
	if err != nil {
		httpx.WriteServiceError(h.logger, w, r, err)
		return
	}
	resp := roadmapResponse{
		TodayIST:  view.TodayIST.Format(time.DateOnly),
		Program:   toProgramDTO(view.Program),
		Days:      make([]roadmapDayDTO, 0, len(view.Days)),
		Resources: make([]resourceDTO, 0),
	}
	seen := make(map[string]bool)
	for _, day := range view.Days {
		for _, entry := range []*models.RoadmapEntry{day.DSA, day.Core} {
			if entry == nil {
				continue
			}
			for _, r := range entry.Resources {
				id := r.ID.String()
				if !seen[id] {
					seen[id] = true
					resp.Resources = append(resp.Resources, toResourceDTO(r))
				}
			}
		}
		resp.Days = append(resp.Days, roadmapDayDTO{
			DayNumber: day.DayNumber,
			Date:      day.ScheduledDate.Format(time.DateOnly),
			DSA:       toRoadmapEntryDTO(day.DSA),
			Core:      toRoadmapEntryDTO(day.Core),
		})
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.WriteJSON(w, http.StatusOK, resp)
}
