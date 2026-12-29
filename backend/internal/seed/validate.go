package seed

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"csgrind/backend/internal/calendar"
	"csgrind/backend/internal/models"
)

const (
	daysPerTrack = calendar.TotalDays
	quoteSlots   = 366
)

var (
	slugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

	// The DSA track has exactly one subject. The Core track is organised into
	// any number of subjects (programming, backend, frontend, AI, etc.).
	dsaSubjectCodes = []string{"DSA"}
	requiredTracks  = []models.Track{models.TrackDSA, models.TrackCoreCS}
)

type problemList struct {
	items []string
}

func (p *problemList) add(format string, args ...any) {
	p.items = append(p.items, fmt.Sprintf(format, args...))
}

// Validate checks the parsed bundle against every curriculum and quote
// invariant. It does not require digests to be populated.
func Validate(bundle *Bundle) error {
	if bundle == nil {
		return &ValidationError{Problems: []string{"seed bundle is nil"}}
	}
	problems := validateBundle(bundle)
	if len(problems) > 0 {
		return &ValidationError{Problems: problems}
	}
	return nil
}

func validateBundle(bundle *Bundle) []string {
	p := &problemList{}
	validateCurriculum(bundle.Curriculum, p)
	validateQuotes(bundle.Quotes, p)
	return p.items
}

func validateCurriculum(files []CurriculumFile, p *problemList) {
	trackCounts := make(map[models.Track]int)
	globalSubjectCodes := make(map[string]string)
	globalSubjectSlugs := make(map[string]string)

	for i := range files {
		file := &files[i]
		label := fmt.Sprintf("curriculum file %d", i+1)
		track := models.Track(file.Track)

		if file.Version != seedFormatVersion {
			p.add("%s: version must be %d, got %d", label, seedFormatVersion, file.Version)
		}
		if !track.Valid() {
			p.add("%s: track must be DSA or CORE_CS, got %q", label, file.Track)
		} else {
			label = fmt.Sprintf("curriculum[%s]", track)
			trackCounts[track]++
			if trackCounts[track] > 1 {
				p.add("%s: duplicate curriculum file for track", label)
			}
		}

		subjectByCode := make(map[string]*Subject)
		topicByKey := make(map[string]*Topic)
		subtopicByKey := make(map[string]*Subtopic)

		if len(file.Subjects) == 0 {
			p.add("%s: at least one subject is required", label)
		}

		for si := range file.Subjects {
			subject := &file.Subjects[si]
			slabel := fmt.Sprintf("%s subject %q", label, subject.Code)
			if strings.TrimSpace(subject.Code) == "" {
				p.add("%s: code must not be blank", slabel)
			}
			if strings.TrimSpace(subject.Name) == "" {
				p.add("%s: name must not be blank", slabel)
			}
			if !slugPattern.MatchString(subject.Slug) {
				p.add("%s: slug %q must be lowercase letters, digits, and single hyphens", slabel, subject.Slug)
			}
			if subject.DisplayOrder < 0 {
				p.add("%s: display_order must not be negative", slabel)
			}
			if subject.Code != "" {
				if prev, ok := globalSubjectCodes[subject.Code]; ok {
					p.add("%s: duplicate subject code (already defined in %s)", slabel, prev)
				} else {
					globalSubjectCodes[subject.Code] = label
				}
				if _, exists := subjectByCode[subject.Code]; !exists {
					subjectByCode[subject.Code] = subject
				}
			}
			if subject.Slug != "" {
				if prev, ok := globalSubjectSlugs[subject.Slug]; ok {
					p.add("%s: duplicate subject slug %q (already defined in %s)", slabel, subject.Slug, prev)
				} else {
					globalSubjectSlugs[subject.Slug] = label
				}
			}

			if len(subject.Topics) == 0 {
				p.add("%s: at least one topic is required", slabel)
			}

			topicSlugs := make(map[string]struct{})
			for ti := range subject.Topics {
				topic := &subject.Topics[ti]
				tlabel := fmt.Sprintf("%s topic %q", slabel, topic.Slug)
				validateSlugTitleObjectives(tlabel, topic.Slug, topic.Title, topic.LearningObjectives, topic.DisplayOrder, p)
				if !models.Difficulty(topic.Difficulty).Valid() {
					p.add("%s: difficulty must be EASY, MEDIUM, or HARD, got %q", tlabel, topic.Difficulty)
				}
				if topic.EstimatedMinutes != nil && *topic.EstimatedMinutes <= 0 {
					p.add("%s: estimated_minutes must be positive", tlabel)
				}
				if topic.Slug != "" {
					if _, dup := topicSlugs[topic.Slug]; dup {
						p.add("%s: duplicate topic slug within subject", tlabel)
					}
					topicSlugs[topic.Slug] = struct{}{}
				}
				key := subjectTopicKey(subject.Code, topic.Slug)
				if _, exists := topicByKey[key]; !exists {
					topicByKey[key] = topic
				}

				if len(topic.Subtopics) == 0 {
					p.add("%s: at least one subtopic is required", tlabel)
				}

				subtopicSlugs := make(map[string]struct{})
				for sti := range topic.Subtopics {
					subtopic := &topic.Subtopics[sti]
					stlabel := fmt.Sprintf("%s subtopic %q", tlabel, subtopic.Slug)
					validateSlugTitleObjectives(stlabel, subtopic.Slug, subtopic.Title, subtopic.LearningObjectives, subtopic.DisplayOrder, p)
					if subtopic.Difficulty != "" && !models.Difficulty(subtopic.Difficulty).Valid() {
						p.add("%s: difficulty must be EASY, MEDIUM, HARD, or omitted, got %q", stlabel, subtopic.Difficulty)
					}
					if subtopic.EstimatedMinutes != nil && *subtopic.EstimatedMinutes <= 0 {
						p.add("%s: estimated_minutes must be positive", stlabel)
					}
					if subtopic.Slug != "" {
						if _, dup := subtopicSlugs[subtopic.Slug]; dup {
							p.add("%s: duplicate subtopic slug within topic", stlabel)
						}
						subtopicSlugs[subtopic.Slug] = struct{}{}
					}
					skey := subjectTopicSubtopicKey(subject.Code, topic.Slug, subtopic.Slug)
					if _, exists := subtopicByKey[skey]; !exists {
						subtopicByKey[skey] = subtopic
					}
				}
			}
		}

		if track.Valid() {
			validateSubjectSet(track, label, file.Subjects, p)
		}

		validateDays(file, label, subjectByCode, topicByKey, subtopicByKey, p)
	}

	for _, track := range requiredTracks {
		if trackCounts[track] == 0 {
			p.add("curriculum[%s]: missing curriculum file", track)
		}
	}
}

func validateSubjectSet(track models.Track, label string, subjects []Subject, p *problemList) {
	if track != models.TrackDSA {
		// Core CS can contain any number of subject groups. Code/slug uniqueness
		// and non-blank values are enforced while iterating subjects.
		return
	}
	expected := make(map[string]struct{}, len(dsaSubjectCodes))
	for _, code := range dsaSubjectCodes {
		expected[code] = struct{}{}
	}
	seen := make(map[string]struct{})
	for i := range subjects {
		code := subjects[i].Code
		if _, ok := expected[code]; !ok {
			p.add("%s: subject code %q is not allowed for track %s", label, code, track)
			continue
		}
		if _, dup := seen[code]; dup {
			p.add("%s: duplicate subject code %q", label, code)
		}
		seen[code] = struct{}{}
	}
	for _, code := range dsaSubjectCodes {
		if _, ok := seen[code]; !ok {
			p.add("%s: missing required subject %q", label, code)
		}
	}
}

func validateSlugTitleObjectives(label, slug, title string, objectives []string, displayOrder int16, p *problemList) {
	if !slugPattern.MatchString(slug) {
		p.add("%s: slug must be lowercase letters, digits, and single hyphens", label)
	}
	if strings.TrimSpace(title) == "" {
		p.add("%s: title must not be blank", label)
	}
	if displayOrder < 0 {
		p.add("%s: display_order must not be negative", label)
	}
	if len(objectives) == 0 {
		p.add("%s: at least one learning objective is required", label)
	}
	for i, objective := range objectives {
		if strings.TrimSpace(objective) == "" {
			p.add("%s: learning objective %d must not be blank", label, i+1)
		}
	}
}

func validateDays(
	file *CurriculumFile,
	label string,
	subjectByCode map[string]*Subject,
	topicByKey map[string]*Topic,
	subtopicByKey map[string]*Subtopic,
	p *problemList,
) {
	if len(file.Days) != daysPerTrack {
		p.add("%s: expected %d days, got %d", label, daysPerTrack, len(file.Days))
	}

	seen := make(map[int16]struct{}, len(file.Days))
	for i := range file.Days {
		day := &file.Days[i]
		dlabel := fmt.Sprintf("%s day %d", label, day.Day)

		if day.Day < 1 || day.Day > daysPerTrack {
			p.add("%s: day must be between 1 and %d", dlabel, daysPerTrack)
		} else if _, dup := seen[day.Day]; dup {
			p.add("%s: duplicate day number", dlabel)
		} else {
			seen[day.Day] = struct{}{}
		}

		if _, ok := subjectByCode[day.Subject]; !ok {
			p.add("%s: subject %q is not defined in this curriculum file", dlabel, day.Subject)
			continue
		}
		if _, ok := topicByKey[subjectTopicKey(day.Subject, day.Topic)]; !ok {
			p.add("%s: topic %q is not defined under subject %q", dlabel, day.Topic, day.Subject)
			continue
		}
		if _, ok := subtopicByKey[subjectTopicSubtopicKey(day.Subject, day.Topic, day.Subtopic)]; !ok {
			p.add("%s: subtopic %q is not defined under %s / %s", dlabel, day.Subtopic, day.Subject, day.Topic)
		}
	}

	if missing := missingSlots(seen, 1, daysPerTrack); len(missing) > 0 {
		p.add("%s: missing day numbers: %s", label, summarizeInts(missing))
	}
}

func validateQuotes(file QuotesFile, p *problemList) {
	if file.Version != seedFormatVersion {
		p.add("quotes.yaml: version must be %d, got %d", seedFormatVersion, file.Version)
	}
	if len(file.Quotes) != quoteSlots {
		p.add("quotes.yaml: expected %d quotes, got %d", quoteSlots, len(file.Quotes))
	}

	seen := make(map[int16]struct{}, len(file.Quotes))
	for i := range file.Quotes {
		q := &file.Quotes[i]
		label := fmt.Sprintf("quotes.yaml quote %d (day_of_year %d)", i+1, q.DayOfYear)
		if q.DayOfYear < 1 || q.DayOfYear > quoteSlots {
			p.add("%s: day_of_year must be between 1 and %d", label, quoteSlots)
		} else if _, dup := seen[q.DayOfYear]; dup {
			p.add("%s: duplicate day_of_year", label)
		} else {
			seen[q.DayOfYear] = struct{}{}
		}
		if strings.TrimSpace(q.Quote) == "" {
			p.add("%s: quote must not be blank", label)
		}
	}
	if missing := missingSlots(seen, 1, quoteSlots); len(missing) > 0 {
		p.add("quotes.yaml: missing day_of_year slots: %s", summarizeInts(missing))
	}
}

func subjectTopicKey(subject, topic string) string {
	return subject + "\x00" + topic
}

func subjectTopicSubtopicKey(subject, topic, subtopic string) string {
	return subject + "\x00" + topic + "\x00" + subtopic
}

func missingSlots(seen map[int16]struct{}, from, to int) []int {
	var missing []int
	for n := from; n <= to; n++ {
		if _, ok := seen[int16(n)]; !ok {
			missing = append(missing, n)
		}
	}
	return missing
}

func summarizeInts(values []int) string {
	const limit = 20
	parts := make([]string, 0, limit+1)
	for i, v := range values {
		if i == limit {
			parts = append(parts, fmt.Sprintf("... (%d more)", len(values)-limit))
			break
		}
		parts = append(parts, strconv.Itoa(v))
	}
	return strings.Join(parts, ", ")
}
