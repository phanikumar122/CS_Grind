package repositories

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"csgrind/backend/internal/calendar"
	"csgrind/backend/internal/db/sqlc"
	"csgrind/backend/internal/models"
)

// ScheduleRepository owns schedule, resource-for-day, and curriculum-option reads.
type ScheduleRepository struct {
	q *sqlc.Queries
}

// Schedules returns schedule queries bound to this store.
func (s *Store) Schedules() *ScheduleRepository { return &ScheduleRepository{q: s.q} }

// GetForDate returns both tracks' schedule entries for an IST date.
func (r *ScheduleRepository) GetForDate(ctx context.Context, date time.Time) ([]models.ScheduleEntry, error) {
	rows, err := r.q.GetSchedulesForDate(ctx, int16(calendar.CurriculumDay(date)))
	if err != nil {
		return nil, fmt.Errorf("get schedules for %s: %w", date.Format(time.DateOnly), err)
	}
	entries := make([]models.ScheduleEntry, 0, len(rows))
	for _, row := range rows {
		entry := models.ScheduleEntry{
			ScheduledDate:            civilDate(date),
			DayNumber:                int16(date.YearDay()),
			Track:                    models.Track(row.Track),
			SubjectID:                row.SubjectID,
			SubjectCode:              row.SubjectCode,
			SubjectName:              row.SubjectName,
			SubjectSlug:              row.SubjectSlug,
			TopicID:                  row.TopicID,
			TopicTitle:               row.TopicTitle,
			TopicSlug:                row.TopicSlug,
			TopicDescription:         row.TopicDescription,
			TopicDifficulty:          models.Difficulty(row.TopicDifficulty),
			TopicEstimatedMinutes:    row.TopicEstimatedMinutes,
			TopicObjectives:          row.TopicLearningObjectives,
			SubtopicID:               row.SubtopicID,
			SubtopicTitle:            row.SubtopicTitle,
			SubtopicSlug:             row.SubtopicSlug,
			SubtopicDescription:      row.SubtopicDescription,
			SubtopicEstimatedMinutes: row.SubtopicEstimatedMinutes,
			SubtopicObjectives:       row.SubtopicLearningObjectives,
		}
		if row.SubtopicDifficulty != nil {
			d := models.Difficulty(*row.SubtopicDifficulty)
			entry.SubtopicDifficulty = &d
		}
		if calendar.IsLeapDay(date) {
			entry.SubtopicTitle = "Leap day review: " + entry.SubtopicTitle
			entry.SubtopicDescription = "Use this extra day to revisit yesterday's concepts, practise weak areas, and consolidate your notes. The annual roadmap resumes tomorrow."
			entry.SubtopicObjectives = []string{"Recall the key ideas without notes.", "Revisit one difficult exercise and explain the solution.", "Record what to review next."}
		}
		entries = append(entries, entry)
	}
	return entries, nil
}

// ListResourcesForSchedule returns approved resources linked to a topic or subtopic.
func (r *ScheduleRepository) ListResourcesForSchedule(ctx context.Context, topicID, subtopicID uuid.UUID) ([]models.ResourceSummary, error) {
	rows, err := r.q.ListResourcesForSchedule(ctx, sqlc.ListResourcesForScheduleParams{
		TopicID:    topicID,
		SubtopicID: &subtopicID,
	})
	if err != nil {
		return nil, fmt.Errorf("list resources for schedule: %w", err)
	}
	resources := make([]models.ResourceSummary, 0, len(rows))
	for _, row := range rows {
		resource := models.ResourceSummary{
			ID:          row.ID,
			Title:       row.Title,
			URL:         row.Url,
			Description: row.Description,
			Category:    row.CategoryName,
			CheckedAt:   timestampPtr(row.LastCheckedAt),
		}
		applyResourceMetadata(&resource, row.Metadata)
		if row.IsDailyReference {
			resource.Scope = "subtopic"
		}
		resources = append(resources, resource)
	}
	return resources, nil
}

// ListCurriculumOptions returns subjects -> topics -> subtopics for pickers.
func (r *ScheduleRepository) ListCurriculumOptions(ctx context.Context) ([]models.SubjectOption, error) {
	rows, err := r.q.ListCurriculumOptions(ctx)
	if err != nil {
		return nil, fmt.Errorf("list curriculum options: %w", err)
	}

	var subjects []models.SubjectOption
	subjectIndex := make(map[uuid.UUID]int)
	topicIndex := make(map[uuid.UUID]int)
	subtopicIndex := make(map[uuid.UUID]int)

	for _, row := range rows {
		si, ok := subjectIndex[row.SubjectID]
		if !ok {
			si = len(subjects)
			subjectIndex[row.SubjectID] = si
			subjects = append(subjects, models.SubjectOption{
				ID:     row.SubjectID,
				Track:  models.Track(row.SubjectTrack),
				Code:   row.SubjectCode,
				Name:   row.SubjectName,
				Slug:   row.SubjectSlug,
				Topics: []models.TopicOption{},
			})
		}
		if row.TopicID == nil {
			continue
		}
		ti, ok := topicIndex[*row.TopicID]
		if !ok {
			ti = len(subjects[si].Topics)
			topicIndex[*row.TopicID] = ti
			subjects[si].Topics = append(subjects[si].Topics, models.TopicOption{
				ID:        *row.TopicID,
				Title:     derefString(row.TopicTitle),
				Slug:      derefString(row.TopicSlug),
				Subtopics: []models.SubtopicOption{},
			})
		}
		if row.SubtopicID == nil {
			continue
		}
		if _, exists := subtopicIndex[*row.SubtopicID]; exists {
			continue
		}
		subtopicIndex[*row.SubtopicID] = len(subjects[si].Topics[ti].Subtopics)
		subjects[si].Topics[ti].Subtopics = append(subjects[si].Topics[ti].Subtopics, models.SubtopicOption{
			ID:    *row.SubtopicID,
			Title: derefString(row.SubtopicTitle),
			Slug:  derefString(row.SubtopicSlug),
		})
	}
	return subjects, nil
}

func derefString(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

// ListRoadmap returns all scheduled days with both tracks grouped together.
func (r *ScheduleRepository) ListRoadmap(ctx context.Context, year int) ([]models.RoadmapDay, error) {
	rows, err := r.q.ListRoadmapEntries(ctx)
	if err != nil {
		return nil, fmt.Errorf("list roadmap entries: %w", err)
	}

	resourceRows, err := r.q.ListRoadmapResources(ctx)
	if err != nil {
		return nil, fmt.Errorf("list roadmap resources: %w", err)
	}
	type link struct {
		resource   models.ResourceSummary
		subtopicID *uuid.UUID
	}
	byTopic := make(map[uuid.UUID][]link)
	for _, row := range resourceRows {
		resource := models.ResourceSummary{ID: row.ID, Title: row.Title, URL: row.Url, Description: row.Description, Category: row.CategoryName, CheckedAt: timestampPtr(row.LastCheckedAt), Scope: "topic"}
		if row.SubtopicID != nil {
			resource.Scope = "subtopic"
		}
		applyResourceMetadata(&resource, row.Metadata)
		byTopic[row.TopicID] = append(byTopic[row.TopicID], link{resource, row.SubtopicID})
	}
	days := make([]models.RoadmapDay, 0)
	index := make(map[int]int)
	for _, row := range rows {
		dayNumber := int(row.DayNumber)
		i, ok := index[dayNumber]
		if !ok {
			i = len(days)
			index[dayNumber] = i
			days = append(days, models.RoadmapDay{
				DayNumber:     dayNumber,
				ScheduledDate: civilDate(row.ScheduledDate.Time),
			})
		}
		entry := &models.RoadmapEntry{
			Track:            models.Track(row.Track),
			SubjectCode:      row.SubjectCode,
			SubjectName:      row.SubjectName,
			TopicTitle:       row.TopicTitle,
			TopicSlug:        row.TopicSlug,
			SubtopicTitle:    row.SubtopicTitle,
			SubtopicSlug:     row.SubtopicSlug,
			Difficulty:       models.Difficulty(row.Difficulty),
			EstimatedMinutes: row.EstimatedMinutes,
		}

		seen := make(map[uuid.UUID]int)
		for _, link := range byTopic[row.TopicID] {
			if link.subtopicID != nil && *link.subtopicID != row.SubtopicID {
				continue
			}
			if i, exists := seen[link.resource.ID]; exists {
				if link.resource.Scope == "subtopic" {
					entry.Resources[i] = link.resource
				}
				continue
			}
			seen[link.resource.ID] = len(entry.Resources)
			entry.Resources = append(entry.Resources, link.resource)
		}
		// The seed is a recurring template, so historical finale wording must
		// describe the projected year too.
		if row.DayNumber == 365 {
			entry.SubtopicTitle = strings.NewReplacer("2027", fmt.Sprint(year), "2028", fmt.Sprint(year+1)).Replace(entry.SubtopicTitle)
		}
		if entry.Track == models.TrackDSA {
			days[i].DSA = entry
		} else {
			days[i].Core = entry
		}
	}
	annual := make([]models.RoadmapDay, 0, calendar.DaysInYear(year))
	for day := 1; day <= calendar.DaysInYear(year); day++ {
		date, err := calendar.DateInYear(year, day)
		if err != nil {
			return nil, err
		}
		templateIndex, exists := index[calendar.CurriculumDay(date)]
		if !exists {
			continue
		}
		mapped := days[templateIndex]
		mapped.DayNumber, mapped.ScheduledDate = day, date
		if calendar.IsLeapDay(date) {
			if mapped.DSA != nil {
				clone := *mapped.DSA
				clone.SubtopicTitle = "Leap day review: " + clone.SubtopicTitle
				mapped.DSA = &clone
			}
			if mapped.Core != nil {
				clone := *mapped.Core
				clone.SubtopicTitle = "Leap day review: " + clone.SubtopicTitle
				mapped.Core = &clone
			}
		}
		annual = append(annual, mapped)
	}
	return annual, nil
}

func applyResourceMetadata(resource *models.ResourceSummary, data []byte) {
	var meta struct {
		Provider string `json:"provider"`
		Kind     string `json:"kind"`
		Author   string `json:"author"`
		Note     string `json:"note"`
	}
	if json.Unmarshal(data, &meta) != nil {
		return
	}
	resource.Provider, resource.Kind, resource.Author, resource.Note = meta.Provider, meta.Kind, meta.Author, meta.Note
}
