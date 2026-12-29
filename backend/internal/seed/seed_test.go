package seed

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"testing/fstest"

	"gopkg.in/yaml.v3"
)

func ptr16(v int16) *int16 { return &v }

type coreSpec struct {
	code     string
	name     string
	slug     string
	topic    string
	subtopic string
}

var coreSpecs = []coreSpec{
	{code: "OS", name: "Operating Systems", slug: "operating-systems", topic: "processes", subtopic: "process-basics"},
	{code: "DBMS", name: "Database Management Systems", slug: "dbms", topic: "relational-model", subtopic: "relational-basics"},
	{code: "CN", name: "Computer Networks", slug: "computer-networks", topic: "layers", subtopic: "layer-basics"},
	{code: "OOP", name: "Object-Oriented Programming", slug: "oop", topic: "classes", subtopic: "class-basics"},
}

func validDSAFile() CurriculumFile {
	days := make([]CurriculumDay, 0, 365)
	for day := 1; day <= 365; day++ {
		subtopic := "traversal"
		if day%2 == 0 {
			subtopic = "two-pointers"
		}
		days = append(days, CurriculumDay{Day: int16(day), Subject: "DSA", Topic: "arrays", Subtopic: subtopic})
	}

	return CurriculumFile{
		Version: 1,
		Track:   "DSA",
		Subjects: []Subject{
			{
				Code:         "DSA",
				Name:         "Data Structures & Algorithms",
				Slug:         "dsa",
				Description:  "Problem-solving foundations.",
				DisplayOrder: 1,
				Topics: []Topic{
					{
						Slug:               "arrays",
						Title:              "Arrays",
						Description:        "Contiguous sequence fundamentals.",
						Difficulty:         "EASY",
						EstimatedMinutes:   ptr16(90),
						LearningObjectives: []string{"Analyze array time and space trade-offs"},
						DisplayOrder:       1,
						Subtopics: []Subtopic{
							{
								Slug:               "traversal",
								Title:              "Traversal & Prefix Sums",
								Description:        "Linear passes and prefix aggregates.",
								LearningObjectives: []string{"Implement prefix sums"},
								Difficulty:         "EASY",
								EstimatedMinutes:   ptr16(60),
								DisplayOrder:       1,
							},
							{
								Slug:               "two-pointers",
								Title:              "Two Pointers",
								Description:        "Opposite-direction and fast/slow pointers.",
								LearningObjectives: []string{"Reason about pointer invariants"},
								DisplayOrder:       2,
							},
						},
					},
				},
			},
		},
		Days: days,
	}
}

func validCoreFile() CurriculumFile {
	subjects := make([]Subject, 0, len(coreSpecs))
	for i, spec := range coreSpecs {
		subjects = append(subjects, Subject{
			Code:         spec.code,
			Name:         spec.name,
			Slug:         spec.slug,
			Description:  spec.name + " fundamentals.",
			DisplayOrder: int16(i + 1),
			Topics: []Topic{
				{
					Slug:               spec.topic,
					Title:              spec.name + " Topic",
					Description:        "Topic description.",
					Difficulty:         "MEDIUM",
					EstimatedMinutes:   ptr16(120),
					LearningObjectives: []string{"Explain " + spec.topic},
					DisplayOrder:       1,
					Subtopics: []Subtopic{
						{
							Slug:               spec.subtopic,
							Title:              spec.name + " Subtopic",
							Description:        "Subtopic description.",
							LearningObjectives: []string{"Apply " + spec.subtopic},
							DisplayOrder:       1,
						},
					},
				},
			},
		})
	}

	days := make([]CurriculumDay, 0, 365)
	for day := 1; day <= 365; day++ {
		spec := coreSpecs[(day-1)%len(coreSpecs)]
		days = append(days, CurriculumDay{Day: int16(day), Subject: spec.code, Topic: spec.topic, Subtopic: spec.subtopic})
	}

	return CurriculumFile{Version: 1, Track: "CORE_CS", Subjects: subjects, Days: days}
}

func validQuotesFile() QuotesFile {
	quotes := make([]Quote, 0, 366)
	for day := 1; day <= 366; day++ {
		quotes = append(quotes, Quote{DayOfYear: int16(day), Quote: fmt.Sprintf("Quote %d", day)})
	}
	return QuotesFile{Version: 1, Quotes: quotes}
}

func validBundleForTest() *Bundle {
	return &Bundle{
		Curriculum: []CurriculumFile{validDSAFile(), validCoreFile()},
		Quotes:     validQuotesFile(),
	}
}

func mustYAML(t *testing.T, value any) []byte {
	t.Helper()
	data, err := yaml.Marshal(value)
	if err != nil {
		t.Fatalf("marshal YAML: %v", err)
	}
	return data
}

func validSeedMapFS(t *testing.T) fstest.MapFS {
	t.Helper()
	return fstest.MapFS{
		"curriculum/dsa.yaml":     {Data: mustYAML(t, validDSAFile())},
		"curriculum/core_cs.yaml": {Data: mustYAML(t, validCoreFile())},
		"quotes.yaml":             {Data: mustYAML(t, validQuotesFile())},
	}
}

func requireProblem(t *testing.T, err error, substr string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected validation error containing %q, got nil", substr)
	}
	var validationErr *ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("error type = %T (%v), want *ValidationError", err, err)
	}
	if !strings.Contains(err.Error(), substr) {
		t.Fatalf("error %q does not contain %q", err.Error(), substr)
	}
}

func TestLoadFSValid(t *testing.T) {
	t.Parallel()

	fsys := validSeedMapFS(t)
	bundle, err := LoadFS(fsys)
	if err != nil {
		t.Fatalf("LoadFS() error = %v", err)
	}
	if len(bundle.Curriculum) != 2 {
		t.Fatalf("curriculum files = %d, want 2", len(bundle.Curriculum))
	}
	if len(bundle.Curriculum[0].Days) != 365 || len(bundle.Curriculum[1].Days) != 365 {
		t.Fatalf("day counts = %d, %d; want 365, 365", len(bundle.Curriculum[0].Days), len(bundle.Curriculum[1].Days))
	}
	if len(bundle.Quotes.Quotes) != 366 {
		t.Fatalf("quotes = %d, want 366", len(bundle.Quotes.Quotes))
	}
	if len(bundle.CurriculumDigest) != 64 || len(bundle.QuotesDigest) != 64 {
		t.Fatalf("digests must be 64-char sha256 hex: curriculum=%q quotes=%q", bundle.CurriculumDigest, bundle.QuotesDigest)
	}
	if err := Validate(bundle); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}

	again, err := LoadFS(fsys)
	if err != nil {
		t.Fatalf("second LoadFS() error = %v", err)
	}
	if again.CurriculumDigest != bundle.CurriculumDigest || again.QuotesDigest != bundle.QuotesDigest {
		t.Fatal("digests are not deterministic for identical input")
	}
}

func TestLoadFSParseErrors(t *testing.T) {
	t.Parallel()

	t.Run("unknown curriculum field", func(t *testing.T) {
		fsys := validSeedMapFS(t)
		fsys["curriculum/dsa.yaml"].Data = append(fsys["curriculum/dsa.yaml"].Data, []byte("\nbogus_field: true\n")...)
		_, err := LoadFS(fsys)
		requireProblem(t, err, "bogus_field")
	})

	t.Run("unknown quote field", func(t *testing.T) {
		fsys := validSeedMapFS(t)
		fsys["quotes.yaml"].Data = []byte("version: 1\nquotes:\n  - day_of_year: 1\n    quote: hi\n    bogus: 1\n")
		_, err := LoadFS(fsys)
		requireProblem(t, err, "bogus")
	})

	t.Run("multiple documents", func(t *testing.T) {
		fsys := validSeedMapFS(t)
		fsys["curriculum/dsa.yaml"].Data = append(fsys["curriculum/dsa.yaml"].Data, []byte("\n---\nversion: 1\n")...)
		_, err := LoadFS(fsys)
		requireProblem(t, err, "multiple YAML documents")
	})

	t.Run("empty file", func(t *testing.T) {
		fsys := validSeedMapFS(t)
		fsys["quotes.yaml"].Data = []byte("   \n")
		_, err := LoadFS(fsys)
		requireProblem(t, err, "file is empty")
	})

	t.Run("missing quotes file", func(t *testing.T) {
		fsys := validSeedMapFS(t)
		delete(fsys, "quotes.yaml")
		_, err := LoadFS(fsys)
		requireProblem(t, err, "quotes.yaml")
	})

	t.Run("missing curriculum directory", func(t *testing.T) {
		fsys := validSeedMapFS(t)
		delete(fsys, "curriculum/dsa.yaml")
		delete(fsys, "curriculum/core_cs.yaml")
		_, err := LoadFS(fsys)
		requireProblem(t, err, "curriculum/: read directory")
	})

	t.Run("no yaml files in curriculum directory", func(t *testing.T) {
		fsys := validSeedMapFS(t)
		delete(fsys, "curriculum/dsa.yaml")
		delete(fsys, "curriculum/core_cs.yaml")
		fsys["curriculum/README.md"] = &fstest.MapFile{Data: []byte("docs only")}
		_, err := LoadFS(fsys)
		requireProblem(t, err, "no .yaml files found")
	})
}

func TestValidateCurriculumInvariants(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		mutate func(*Bundle)
		want   string
	}{
		{
			name:   "missing core track",
			mutate: func(b *Bundle) { b.Curriculum = b.Curriculum[:1] },
			want:   "curriculum[CORE_CS]: missing curriculum file",
		},
		{
			name: "duplicate track",
			mutate: func(b *Bundle) {
				b.Curriculum[1].Track = "DSA"
			},
			want: "duplicate curriculum file for track",
		},
		{
			name: "invalid track",
			mutate: func(b *Bundle) {
				b.Curriculum[0].Track = "DEV"
			},
			want: `track must be DSA or CORE_CS, got "DEV"`,
		},
		{
			name: "missing day",
			mutate: func(b *Bundle) {
				b.Curriculum[0].Days = b.Curriculum[0].Days[:364]
			},
			want: "expected 365 days, got 364",
		},
		{
			name: "missing day number with full count",
			mutate: func(b *Bundle) {
				b.Curriculum[0].Days[364].Day = 1
			},
			want: "duplicate day number",
		},
		{
			name: "day out of range",
			mutate: func(b *Bundle) {
				b.Curriculum[0].Days[364].Day = 366
			},
			want: "day must be between 1 and 365",
		},
		{
			name: "unknown subtopic",
			mutate: func(b *Bundle) {
				b.Curriculum[0].Days[0].Subtopic = "graphs"
			},
			want: `subtopic "graphs" is not defined`,
		},
		{
			name: "unknown topic",
			mutate: func(b *Bundle) {
				b.Curriculum[0].Days[0].Topic = "trees"
			},
			want: `topic "trees" is not defined`,
		},
		{
			name: "cross-track subject reference",
			mutate: func(b *Bundle) {
				b.Curriculum[0].Days[0].Subject = "OS"
			},
			want: `subject "OS" is not defined in this curriculum file`,
		},
		{
			name: "missing DSA subject code",
			mutate: func(b *Bundle) {
				b.Curriculum[0].Subjects[0].Code = "DS"
			},
			want: `missing required subject "DSA"`,
		},
		{
			name: "subject not allowed for track",
			mutate: func(b *Bundle) {
				b.Curriculum[0].Subjects = append(b.Curriculum[0].Subjects, Subject{
					Code: "OS", Name: "OS", Slug: "os-copy",
					Topics: []Topic{{Slug: "x", Title: "X", Difficulty: "EASY", LearningObjectives: []string{"x"}, Subtopics: []Subtopic{{Slug: "y", Title: "Y", LearningObjectives: []string{"y"}}}}},
				})
			},
			want: `subject code "OS" is not allowed for track DSA`,
		},
		{
			name: "duplicate subject slug across tracks",
			mutate: func(b *Bundle) {
				b.Curriculum[1].Subjects[0].Slug = "dsa"
			},
			want: `duplicate subject slug "dsa"`,
		},
		{
			name: "invalid topic difficulty",
			mutate: func(b *Bundle) {
				b.Curriculum[0].Subjects[0].Topics[0].Difficulty = "EXPERT"
			},
			want: `difficulty must be EASY, MEDIUM, or HARD, got "EXPERT"`,
		},
		{
			name: "invalid subtopic difficulty",
			mutate: func(b *Bundle) {
				b.Curriculum[0].Subjects[0].Topics[0].Subtopics[1].Difficulty = "TRIVIAL"
			},
			want: `difficulty must be EASY, MEDIUM, HARD, or omitted, got "TRIVIAL"`,
		},
		{
			name: "topic without objectives",
			mutate: func(b *Bundle) {
				b.Curriculum[0].Subjects[0].Topics[0].LearningObjectives = nil
			},
			want: "at least one learning objective is required",
		},
		{
			name: "blank subtopic objective",
			mutate: func(b *Bundle) {
				b.Curriculum[0].Subjects[0].Topics[0].Subtopics[1].LearningObjectives = []string{"ok", "  "}
			},
			want: "learning objective 2 must not be blank",
		},
		{
			name: "topic without subtopics",
			mutate: func(b *Bundle) {
				b.Curriculum[0].Subjects[0].Topics[0].Subtopics = nil
			},
			want: "at least one subtopic is required",
		},
		{
			name: "bad slug",
			mutate: func(b *Bundle) {
				b.Curriculum[0].Subjects[0].Topics[0].Slug = "Bad Slug"
			},
			want: "slug must be lowercase letters, digits, and single hyphens",
		},
		{
			name: "non-positive estimated minutes",
			mutate: func(b *Bundle) {
				b.Curriculum[0].Subjects[0].Topics[0].EstimatedMinutes = ptr16(0)
			},
			want: "estimated_minutes must be positive",
		},
		{
			name: "blank title",
			mutate: func(b *Bundle) {
				b.Curriculum[0].Subjects[0].Topics[0].Title = "   "
			},
			want: "title must not be blank",
		},
		{
			name: "wrong version",
			mutate: func(b *Bundle) {
				b.Curriculum[0].Version = 2
			},
			want: "version must be 1, got 2",
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			bundle := validBundleForTest()
			tt.mutate(bundle)
			requireProblem(t, Validate(bundle), tt.want)
		})
	}
}

func TestValidateQuotesInvariants(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		mutate func(*Bundle)
		want   string
	}{
		{
			name:   "too few quotes",
			mutate: func(b *Bundle) { b.Quotes.Quotes = b.Quotes.Quotes[:365] },
			want:   "expected 366 quotes, got 365",
		},
		{
			name: "duplicate slot",
			mutate: func(b *Bundle) {
				b.Quotes.Quotes[365].DayOfYear = 1
			},
			want: "duplicate day_of_year",
		},
		{
			name: "out of range slot",
			mutate: func(b *Bundle) {
				b.Quotes.Quotes[365].DayOfYear = 367
			},
			want: "day_of_year must be between 1 and 366",
		},
		{
			name:   "blank quote",
			mutate: func(b *Bundle) { b.Quotes.Quotes[10].Quote = "  " },
			want:   "quote must not be blank",
		},
		{
			name:   "wrong version",
			mutate: func(b *Bundle) { b.Quotes.Version = 0 },
			want:   "version must be 1, got 0",
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			bundle := validBundleForTest()
			tt.mutate(bundle)
			requireProblem(t, Validate(bundle), tt.want)
		})
	}
}

func TestValidationErrorMessageIsBounded(t *testing.T) {
	t.Parallel()

	problems := make([]string, 15)
	for i := range problems {
		problems[i] = fmt.Sprintf("problem %d", i+1)
	}
	msg := (&ValidationError{Problems: problems}).Error()
	if !strings.Contains(msg, "15 problems") || !strings.Contains(msg, "and 3 more") {
		t.Fatalf("unexpected message: %s", msg)
	}
	if strings.Contains(msg, "problem 13") {
		t.Fatalf("message should not include problems beyond the cap: %s", msg)
	}
}

func TestValidateNilBundle(t *testing.T) {
	t.Parallel()
	requireProblem(t, Validate(nil), "seed bundle is nil")
}

func TestValidateAllowsCustomCoreSubjectGroups(t *testing.T) {
	t.Parallel()
	bundle := validBundleForTest()
	bundle.Curriculum[1].Subjects = append(bundle.Curriculum[1].Subjects, Subject{
		Code: "AGENTIC_AI",
		Name: "Agentic AI",
		Slug: "agentic-ai",
		Topics: []Topic{{
			Slug: "agents-101", Title: "Agents 101", Difficulty: "MEDIUM",
			LearningObjectives: []string{"Explain the agent loop"},
			Subtopics: []Subtopic{{
				Slug: "agent-loop", Title: "The agent loop", LearningObjectives: []string{"Trace an agent loop"},
			}},
		}},
	})
	if err := Validate(bundle); err != nil {
		t.Fatalf("Validate() rejected an extra Core subject group: %v", err)
	}
}
