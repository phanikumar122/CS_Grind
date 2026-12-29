package seed

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/google/uuid"

	"csgrind/backend/internal/calendar"
	"csgrind/backend/internal/models"
	"csgrind/backend/internal/repositories"
)

// Summary reports what a seed load processed.
type Summary struct {
	Subjects     int
	Topics       int
	Subtopics    int
	ScheduleDays int
	Quotes       int
}

// Loader applies a validated seed bundle in one transaction.
type Loader struct {
	store *repositories.Store
}

// NewLoader creates a Loader.
func NewLoader(store *repositories.Store) *Loader {
	return &Loader{store: store}
}

// Load validates the bundle, upserts all curriculum, schedule, and quote rows,
// and records content digests. Re-running the same bundle is idempotent.
func (l *Loader) Load(ctx context.Context, bundle *Bundle) (Summary, error) {
	if l == nil || l.store == nil {
		return Summary{}, errors.New("seed loader is not configured with a store")
	}
	if bundle == nil {
		return Summary{}, errors.New("seed bundle is nil")
	}
	if bundle.CurriculumDigest == "" || bundle.QuotesDigest == "" {
		return Summary{}, errors.New("seed bundle is missing content digests; load it with LoadFS")
	}
	if err := Validate(bundle); err != nil {
		return Summary{}, err
	}

	var summary Summary
	err := l.store.InTx(ctx, func(tx *repositories.Store) error {
		repo := tx.Curriculum()

		files := append([]CurriculumFile(nil), bundle.Curriculum...)
		sort.SliceStable(files, func(i, j int) bool {
			return trackRank(files[i].Track) < trackRank(files[j].Track)
		})

		topicIDs := make(map[string]uuid.UUID)
		subtopicIDs := make(map[string]uuid.UUID)

		for fi := range files {
			file := &files[fi]
			for si := range file.Subjects {
				subject := &file.Subjects[si]
				subjectID, err := repo.UpsertSubject(ctx, models.SubjectSeed{
					Track:        models.Track(file.Track),
					Code:         subject.Code,
					Name:         subject.Name,
					Slug:         subject.Slug,
					Description:  subject.Description,
					DisplayOrder: subject.DisplayOrder,
				})
				if err != nil {
					return err
				}
				summary.Subjects++

				for ti := range subject.Topics {
					topic := &subject.Topics[ti]
					topicID, err := repo.UpsertTopic(ctx, subjectID, models.TopicSeed{
						Title:              topic.Title,
						Slug:               topic.Slug,
						Description:        topic.Description,
						Difficulty:         models.Difficulty(topic.Difficulty),
						EstimatedMinutes:   topic.EstimatedMinutes,
						LearningObjectives: cleanStrings(topic.LearningObjectives),
						DisplayOrder:       topic.DisplayOrder,
					})
					if err != nil {
						return err
					}
					summary.Topics++
					topicIDs[subjectTopicKey(subject.Code, topic.Slug)] = topicID

					for sti := range topic.Subtopics {
						subtopic := &topic.Subtopics[sti]
						subtopicID, err := repo.UpsertSubtopic(ctx, topicID, models.SubtopicSeed{
							Title:              subtopic.Title,
							Slug:               subtopic.Slug,
							Description:        subtopic.Description,
							LearningObjectives: cleanStrings(subtopic.LearningObjectives),
							Difficulty:         models.Difficulty(subtopic.Difficulty),
							EstimatedMinutes:   subtopic.EstimatedMinutes,
							DisplayOrder:       subtopic.DisplayOrder,
						})
						if err != nil {
							return err
						}
						summary.Subtopics++
						subtopicIDs[subjectTopicSubtopicKey(subject.Code, topic.Slug, subtopic.Slug)] = subtopicID
					}
				}
			}
		}

		for fi := range files {
			file := &files[fi]
			track := models.Track(file.Track)
			for di := range file.Days {
				day := &file.Days[di]
				topicID, ok := topicIDs[subjectTopicKey(day.Subject, day.Topic)]
				if !ok {
					return fmt.Errorf("seed lookup: %s day %d topic %s/%s not loaded", track, day.Day, day.Subject, day.Topic)
				}
				subtopicID, ok := subtopicIDs[subjectTopicSubtopicKey(day.Subject, day.Topic, day.Subtopic)]
				if !ok {
					return fmt.Errorf("seed lookup: %s day %d subtopic %s/%s/%s not loaded", track, day.Day, day.Subject, day.Topic, day.Subtopic)
				}
				date, err := calendar.DateOfDayNumber(int(day.Day))
				if err != nil {
					return fmt.Errorf("seed day %d: %w", day.Day, err)
				}
				if _, err := repo.UpsertDailySchedule(ctx, models.DailyScheduleSeed{
					Track:         track,
					DayNumber:     day.Day,
					ScheduledDate: date,
					TopicID:       topicID,
					SubtopicID:    subtopicID,
				}); err != nil {
					return err
				}
				summary.ScheduleDays++
			}
		}

		quotes := append([]Quote(nil), bundle.Quotes.Quotes...)
		sort.SliceStable(quotes, func(i, j int) bool { return quotes[i].DayOfYear < quotes[j].DayOfYear })
		for i := range quotes {
			q := &quotes[i]
			var author *string
			if q.Author != nil {
				if trimmed := strings.TrimSpace(*q.Author); trimmed != "" {
					author = &trimmed
				}
			}
			if err := repo.UpsertQuote(ctx, models.QuoteSeed{
				DayOfYear: q.DayOfYear,
				Quote:     strings.TrimSpace(q.Quote),
				Author:    author,
			}); err != nil {
				return err
			}
			summary.Quotes++
		}

		// Verify the database now contains exactly the required coverage.
		for _, track := range requiredTracks {
			count, err := repo.CountSchedulesByTrack(ctx, track)
			if err != nil {
				return err
			}
			if count != daysPerTrack {
				return fmt.Errorf("post-load check: %s has %d schedule days, want %d", track, count, daysPerTrack)
			}
		}
		quoteCount, err := repo.CountQuotes(ctx)
		if err != nil {
			return err
		}
		if quoteCount != quoteSlots {
			return fmt.Errorf("post-load check: %d quote slots, want %d", quoteCount, quoteSlots)
		}

		if err := repo.UpsertMetadata(ctx, "curriculum_digest", digestMetadata(bundle.CurriculumDigest, len(files))); err != nil {
			return err
		}
		if err := repo.UpsertMetadata(ctx, "quotes_digest", digestMetadata(bundle.QuotesDigest, 1)); err != nil {
			return err
		}
		if err := repo.UpsertMetadata(ctx, "seed_format_version", []byte(fmt.Sprintf(`{"version":%d}`, seedFormatVersion))); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return Summary{}, fmt.Errorf("load seed: %w", err)
	}
	return summary, nil
}

func trackRank(track string) int {
	switch models.Track(track) {
	case models.TrackDSA:
		return 0
	case models.TrackCoreCS:
		return 1
	default:
		return 2
	}
}

func cleanStrings(values []string) []string {
	cleaned := make([]string, len(values))
	for i, value := range values {
		cleaned[i] = strings.TrimSpace(value)
	}
	return cleaned
}

func digestMetadata(digest string, files int) []byte {
	payload := struct {
		Algorithm string `json:"algorithm"`
		Digest    string `json:"digest"`
		Files     int    `json:"files,omitempty"`
	}{
		Algorithm: "sha256",
		Digest:    digest,
		Files:     files,
	}
	data, _ := json.Marshal(payload)
	return data
}

// LoadQuotes validates and upserts only the quotes table, recording its digest.
// It is the quotes-only counterpart to Load for deployments where the Phase 5
// curriculum has not been authored yet.
func (l *Loader) LoadQuotes(ctx context.Context, file QuotesFile, digest string) (int, error) {
	if l == nil || l.store == nil {
		return 0, errors.New("seed loader is not configured with a store")
	}
	if digest == "" {
		return 0, errors.New("quotes seed is missing its content digest")
	}
	problems := &problemList{}
	validateQuotes(file, problems)
	if len(problems.items) > 0 {
		return 0, &ValidationError{Problems: problems.items}
	}

	quotes := append([]Quote(nil), file.Quotes...)
	sort.SliceStable(quotes, func(i, j int) bool { return quotes[i].DayOfYear < quotes[j].DayOfYear })

	err := l.store.InTx(ctx, func(tx *repositories.Store) error {
		repo := tx.Curriculum()
		for i := range quotes {
			q := &quotes[i]
			var author *string
			if q.Author != nil {
				if trimmed := strings.TrimSpace(*q.Author); trimmed != "" {
					author = &trimmed
				}
			}
			if err := repo.UpsertQuote(ctx, models.QuoteSeed{
				DayOfYear: q.DayOfYear,
				Quote:     strings.TrimSpace(q.Quote),
				Author:    author,
			}); err != nil {
				return err
			}
		}
		count, err := repo.CountQuotes(ctx)
		if err != nil {
			return err
		}
		if count != quoteSlots {
			return fmt.Errorf("post-load check: %d quote slots, want %d", count, quoteSlots)
		}
		return repo.UpsertMetadata(ctx, "quotes_digest", digestMetadata(digest, 1))
	})
	if err != nil {
		return 0, fmt.Errorf("load quotes seed: %w", err)
	}
	return len(quotes), nil
}
