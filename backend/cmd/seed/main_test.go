package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"csgrind/backend/internal/seed"
	"csgrind/backend/internal/testutil"
)

type coreSpec struct {
	code, name, slug, topic, subtopic string
}

func writeSeedDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	curriculumDir := filepath.Join(dir, "curriculum")
	if err := os.MkdirAll(curriculumDir, 0o755); err != nil {
		t.Fatalf("mkdir curriculum: %v", err)
	}

	dsaDays := make([]seed.CurriculumDay, 0, 365)
	for day := 1; day <= 365; day++ {
		dsaDays = append(dsaDays, seed.CurriculumDay{Day: int16(day), Subject: "DSA", Topic: "arrays", Subtopic: "traversal"})
	}
	dsa := seed.CurriculumFile{
		Version: 1,
		Track:   "DSA",
		Subjects: []seed.Subject{{
			Code: "DSA", Name: "Data Structures & Algorithms", Slug: "dsa", DisplayOrder: 1,
			Topics: []seed.Topic{{
				Slug: "arrays", Title: "Arrays", Difficulty: "EASY",
				LearningObjectives: []string{"Analyze arrays"}, DisplayOrder: 1,
				Subtopics: []seed.Subtopic{{
					Slug: "traversal", Title: "Traversal",
					LearningObjectives: []string{"Traverse arrays"}, DisplayOrder: 1,
				}},
			}},
		}},
		Days: dsaDays,
	}

	specs := []coreSpec{
		{"OS", "Operating Systems", "operating-systems", "processes", "process-basics"},
		{"DBMS", "Database Management Systems", "dbms", "relational", "relational-basics"},
		{"CN", "Computer Networks", "computer-networks", "layers", "layer-basics"},
		{"OOP", "Object-Oriented Programming", "oop", "classes", "class-basics"},
	}
	subjects := make([]seed.Subject, 0, len(specs))
	for i, spec := range specs {
		subjects = append(subjects, seed.Subject{
			Code: spec.code, Name: spec.name, Slug: spec.slug, DisplayOrder: int16(i + 1),
			Topics: []seed.Topic{{
				Slug: spec.topic, Title: spec.name + " Topic", Difficulty: "MEDIUM",
				LearningObjectives: []string{"Explain " + spec.topic}, DisplayOrder: 1,
				Subtopics: []seed.Subtopic{{
					Slug: spec.subtopic, Title: spec.subtopic,
					LearningObjectives: []string{"Apply " + spec.subtopic}, DisplayOrder: 1,
				}},
			}},
		})
	}
	coreDays := make([]seed.CurriculumDay, 0, 365)
	for day := 1; day <= 365; day++ {
		spec := specs[(day-1)%len(specs)]
		coreDays = append(coreDays, seed.CurriculumDay{Day: int16(day), Subject: spec.code, Topic: spec.topic, Subtopic: spec.subtopic})
	}
	core := seed.CurriculumFile{Version: 1, Track: "CORE_CS", Subjects: subjects, Days: coreDays}

	quotes := seed.QuotesFile{Version: 1}
	for day := 1; day <= 366; day++ {
		quotes.Quotes = append(quotes.Quotes, seed.Quote{DayOfYear: int16(day), Quote: fmt.Sprintf("Keep going %d", day)})
	}

	writeYAML(t, filepath.Join(curriculumDir, "dsa.yaml"), dsa)
	writeYAML(t, filepath.Join(curriculumDir, "core_cs.yaml"), core)
	writeYAML(t, filepath.Join(dir, "quotes.yaml"), quotes)
	return dir
}

func writeYAML(t *testing.T, path string, value any) {
	t.Helper()
	data, err := yaml.Marshal(value)
	if err != nil {
		t.Fatalf("marshal %s: %v", path, err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func TestRunValidateOnly(t *testing.T) {
	dir := writeSeedDir(t)
	t.Setenv("DATABASE_URL", "")

	var out bytes.Buffer
	if err := run([]string{"-dir", dir, "-validate-only"}, &out); err != nil {
		t.Fatalf("run() error = %v", err)
	}
	got := out.String()
	if !strings.Contains(got, "seed valid: curriculum_files=2 schedule_days=730 quotes=366") {
		t.Fatalf("unexpected output: %q", got)
	}
}

func TestRunLoadsIntoDatabase(t *testing.T) {
	testDB := testutil.NewMigratedDB(t)
	t.Setenv("DATABASE_URL", testDB.DSN)
	dir := writeSeedDir(t)

	var out bytes.Buffer
	if err := run([]string{"-dir", dir}, &out); err != nil {
		t.Fatalf("run() error = %v", err)
	}
	got := out.String()
	for _, want := range []string{
		"seed valid: curriculum_files=2 schedule_days=730 quotes=366",
		"seed loaded: subjects=5 topics=5 subtopics=5 schedule_days=730 quotes=366",
		"digests: curriculum=",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("output missing %q: %s", want, got)
		}
	}

	var schedules, quotes int
	if err := testDB.Pool.QueryRow(t.Context(), "SELECT count(*) FROM daily_schedules").Scan(&schedules); err != nil {
		t.Fatalf("count schedules: %v", err)
	}
	if err := testDB.Pool.QueryRow(t.Context(), "SELECT count(*) FROM motivational_quotes").Scan(&quotes); err != nil {
		t.Fatalf("count quotes: %v", err)
	}
	if schedules != 730 || quotes != 366 {
		t.Fatalf("schedules=%d quotes=%d, want 730 and 366", schedules, quotes)
	}
}

func TestRunRejectsInvalidSeed(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "curriculum"), 0o755); err != nil {
		t.Fatalf("mkdir curriculum: %v", err)
	}
	var out bytes.Buffer
	err := run([]string{"-dir", dir, "-validate-only"}, &out)
	if err == nil {
		t.Fatal("run() error = nil, want validation error")
	}
	if !strings.Contains(err.Error(), "seed validation failed") {
		t.Fatalf("run() error = %v, want seed validation failed", err)
	}
}

func TestRunRequiresDatabaseUnlessValidateOnly(t *testing.T) {
	dir := writeSeedDir(t)
	t.Setenv("DATABASE_URL", "")
	var out bytes.Buffer
	err := run([]string{"-dir", dir}, &out)
	if err == nil || !strings.Contains(err.Error(), "DATABASE_URL is required") {
		t.Fatalf("run() error = %v, want DATABASE_URL required", err)
	}
}

func TestRunQuotesOnlyEmbedded(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	var out bytes.Buffer
	if err := run([]string{"-quotes-only", "-validate-only"}, &out); err != nil {
		t.Fatalf("run(quotes-only validate) error = %v", err)
	}
	if !strings.Contains(out.String(), "quotes valid: quotes=366") {
		t.Fatalf("unexpected output: %q", out.String())
	}
}

func TestRunQuotesOnlyLoadsIntoDatabase(t *testing.T) {
	testDB := testutil.NewMigratedDB(t)
	t.Setenv("DATABASE_URL", testDB.DSN)

	var out bytes.Buffer
	if err := run([]string{"-quotes-only"}, &out); err != nil {
		t.Fatalf("run(quotes-only load) error = %v", err)
	}
	if !strings.Contains(out.String(), "quotes loaded: quotes=366") {
		t.Fatalf("unexpected output: %q", out.String())
	}

	var quotes int
	var first string
	if err := testDB.Pool.QueryRow(t.Context(), `SELECT count(*) FROM motivational_quotes`).Scan(&quotes); err != nil {
		t.Fatalf("count quotes: %v", err)
	}
	if quotes != 366 {
		t.Fatalf("quotes count = %d, want 366", quotes)
	}
	if err := testDB.Pool.QueryRow(t.Context(), `SELECT quote FROM motivational_quotes WHERE day_of_year = 1`).Scan(&first); err != nil {
		t.Fatalf("query quote 1: %v", err)
	}
	if first != "Start before you feel ready; readiness is built by starting." {
		t.Fatalf("quote 1 = %q", first)
	}

	// Re-running is idempotent.
	out.Reset()
	if err := run([]string{"-quotes-only"}, &out); err != nil {
		t.Fatalf("second run(quotes-only load) error = %v", err)
	}
	if err := testDB.Pool.QueryRow(t.Context(), `SELECT count(*) FROM motivational_quotes`).Scan(&quotes); err != nil {
		t.Fatalf("count quotes after rerun: %v", err)
	}
	if quotes != 366 {
		t.Fatalf("quotes count after rerun = %d, want 366", quotes)
	}
}

func TestEmbeddedFullSeedValidates(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	var out bytes.Buffer
	if err := run([]string{"-validate-only"}, &out); err != nil {
		t.Fatalf("run(embedded full validate) error = %v", err)
	}
	if !strings.Contains(out.String(), "seed valid: curriculum_files=2 schedule_days=730 quotes=366") {
		t.Fatalf("unexpected output: %q", out.String())
	}
}
