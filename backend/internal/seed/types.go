// Package seed parses, validates, and loads the predefined curriculum and
// motivational quotes. It never loads learning resources.
package seed

import "fmt"

// Bundle is a fully parsed seed set ready for validation and loading.
type Bundle struct {
	Curriculum       []CurriculumFile
	Quotes           QuotesFile
	CurriculumDigest string
	QuotesDigest     string
}

// CurriculumFile is one track's curriculum: subjects with nested topics and
// subtopics, plus its 365-day schedule.
type CurriculumFile struct {
	Version  int             `yaml:"version"`
	Track    string          `yaml:"track"`
	Subjects []Subject       `yaml:"subjects"`
	Days     []CurriculumDay `yaml:"days"`
}

// Subject is a top-level subject grouping.
type Subject struct {
	Code         string  `yaml:"code"`
	Name         string  `yaml:"name"`
	Slug         string  `yaml:"slug"`
	Description  string  `yaml:"description"`
	DisplayOrder int16   `yaml:"display_order"`
	Topics       []Topic `yaml:"topics"`
}

// Topic groups subtopics within a subject.
type Topic struct {
	Slug               string     `yaml:"slug"`
	Title              string     `yaml:"title"`
	Description        string     `yaml:"description"`
	Difficulty         string     `yaml:"difficulty"`
	EstimatedMinutes   *int16     `yaml:"estimated_minutes"`
	LearningObjectives []string   `yaml:"learning_objectives"`
	DisplayOrder       int16      `yaml:"display_order"`
	Subtopics          []Subtopic `yaml:"subtopics"`
}

// Subtopic is the daily unit of study.
type Subtopic struct {
	Slug               string   `yaml:"slug"`
	Title              string   `yaml:"title"`
	Description        string   `yaml:"description"`
	Difficulty         string   `yaml:"difficulty"`
	EstimatedMinutes   *int16   `yaml:"estimated_minutes"`
	LearningObjectives []string `yaml:"learning_objectives"`
	DisplayOrder       int16    `yaml:"display_order"`
}

// CurriculumDay maps one day number to a subject/topic/subtopic.
type CurriculumDay struct {
	Day      int16  `yaml:"day"`
	Subject  string `yaml:"subject"`
	Topic    string `yaml:"topic"`
	Subtopic string `yaml:"subtopic"`
}

// QuotesFile is the motivational quote seed.
type QuotesFile struct {
	Version int     `yaml:"version"`
	Quotes  []Quote `yaml:"quotes"`
}

// Quote is one day-of-year quote slot.
type Quote struct {
	DayOfYear int16   `yaml:"day_of_year"`
	Quote     string  `yaml:"quote"`
	Author    *string `yaml:"author"`
}

// ValidationError aggregates every problem found in a seed set so authors can
// fix them in one pass.
type ValidationError struct {
	Problems []string
}

const maxProblemsShown = 12

func (e *ValidationError) Error() string {
	if len(e.Problems) <= maxProblemsShown {
		return fmt.Sprintf("seed validation failed (%d problems): %v", len(e.Problems), e.Problems)
	}
	shown := e.Problems[:maxProblemsShown]
	return fmt.Sprintf("seed validation failed (%d problems, first %d shown): %v; ... and %d more",
		len(e.Problems), maxProblemsShown, shown, len(e.Problems)-maxProblemsShown)
}
