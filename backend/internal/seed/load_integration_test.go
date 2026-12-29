package seed

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"csgrind/backend/internal/calendar"
	"csgrind/backend/internal/models"
	"csgrind/backend/internal/repositories"
	"csgrind/backend/internal/testutil"
)

func TestLoaderLoadsIdempotentlyAndUpdates(t *testing.T) {
	testDB := testutil.NewMigratedDB(t)
	ctx := context.Background()
	store := repositories.New(testDB.Pool)
	loader := NewLoader(store)

	bundle, err := LoadFS(validSeedMapFS(t))
	if err != nil {
		t.Fatalf("LoadFS() error = %v", err)
	}

	wantSummary := Summary{Subjects: 5, Topics: 5, Subtopics: 6, ScheduleDays: 730, Quotes: 366}
	summary, err := loader.Load(ctx, bundle)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if summary != wantSummary {
		t.Fatalf("summary = %+v, want %+v", summary, wantSummary)
	}

	repo := store.Curriculum()
	assertCount := func(t *testing.T, label, query string, want int64) {
		t.Helper()
		var got int64
		if err := testDB.Pool.QueryRow(ctx, query).Scan(&got); err != nil {
			t.Fatalf("%s count: %v", label, err)
		}
		if got != want {
			t.Fatalf("%s count = %d, want %d", label, got, want)
		}
	}
	assertCount(t, "subjects", "SELECT count(*) FROM subjects", 5)
	assertCount(t, "topics", "SELECT count(*) FROM topics", 5)
	assertCount(t, "subtopics", "SELECT count(*) FROM subtopics", 6)
	assertCount(t, "daily_schedules", "SELECT count(*) FROM daily_schedules", 730)
	assertCount(t, "motivational_quotes", "SELECT count(*) FROM motivational_quotes", 366)
	assertCount(t, "resources", "SELECT count(*) FROM resources", 0)

	for _, track := range []models.Track{models.TrackDSA, models.TrackCoreCS} {
		count, err := repo.CountSchedulesByTrack(ctx, track)
		if err != nil {
			t.Fatalf("CountSchedulesByTrack(%s): %v", track, err)
		}
		if count != 365 {
			t.Fatalf("%s schedule count = %d, want 365", track, count)
		}

		days, err := repo.ListScheduleDaysByTrack(ctx, track)
		if err != nil {
			t.Fatalf("ListScheduleDaysByTrack(%s): %v", track, err)
		}
		if len(days) != 365 {
			t.Fatalf("%s listed days = %d, want 365", track, len(days))
		}
		for i, day := range days {
			dayNumber := i + 1
			if int(day.DayNumber) != dayNumber {
				t.Fatalf("%s days[%d].DayNumber = %d, want %d", track, i, day.DayNumber, dayNumber)
			}
			wantDate, err := calendar.DateOfDayNumber(dayNumber)
			if err != nil {
				t.Fatalf("DateOfDayNumber(%d): %v", dayNumber, err)
			}
			if got := day.ScheduledDate.Format(time.DateOnly); got != wantDate.Format(time.DateOnly) {
				t.Fatalf("%s day %d date = %s, want %s", track, dayNumber, got, wantDate.Format(time.DateOnly))
			}
			if day.TopicID.String() == "00000000-0000-0000-0000-000000000000" ||
				day.SubtopicID.String() == "00000000-0000-0000-0000-000000000000" {
				t.Fatalf("%s day %d has empty topic/subtopic ID", track, dayNumber)
			}
		}
	}

	// Digests were recorded.
	for key, wantDigest := range map[string]string{
		"curriculum_digest": bundle.CurriculumDigest,
		"quotes_digest":     bundle.QuotesDigest,
	} {
		raw, err := repo.GetMetadata(ctx, key)
		if err != nil {
			t.Fatalf("GetMetadata(%s): %v", key, err)
		}
		var meta struct {
			Algorithm string `json:"algorithm"`
			Digest    string `json:"digest"`
		}
		if err := json.Unmarshal(raw, &meta); err != nil {
			t.Fatalf("decode metadata %s: %v", key, err)
		}
		if meta.Algorithm != "sha256" || meta.Digest != wantDigest {
			t.Fatalf("metadata %s = %+v, want sha256 %s", key, meta, wantDigest)
		}
	}

	dsaDays, err := repo.ListScheduleDaysByTrack(ctx, models.TrackDSA)
	if err != nil {
		t.Fatalf("ListScheduleDaysByTrack(DSA): %v", err)
	}
	firstDayBefore := dsaDays[0]

	// Re-running the same bundle is idempotent and keeps generated IDs stable.
	summaryAgain, err := loader.Load(ctx, bundle)
	if err != nil {
		t.Fatalf("second Load() error = %v", err)
	}
	if summaryAgain != wantSummary {
		t.Fatalf("second summary = %+v, want %+v", summaryAgain, wantSummary)
	}
	assertCount(t, "daily_schedules after rerun", "SELECT count(*) FROM daily_schedules", 730)
	assertCount(t, "motivational_quotes after rerun", "SELECT count(*) FROM motivational_quotes", 366)

	dsaDaysAfter, err := repo.ListScheduleDaysByTrack(ctx, models.TrackDSA)
	if err != nil {
		t.Fatalf("ListScheduleDaysByTrack(DSA) after rerun: %v", err)
	}
	if dsaDaysAfter[0].TopicID != firstDayBefore.TopicID || dsaDaysAfter[0].SubtopicID != firstDayBefore.SubtopicID {
		t.Fatal("re-running the seed changed day 1 topic/subtopic IDs")
	}

	// Changed seed content updates in place without changing the day's identity.
	changedFS := validSeedMapFS(t)
	dsa := validDSAFile()
	dsa.Subjects[0].Topics[0].Title = "Arrays Updated"
	changedFS["curriculum/dsa.yaml"].Data = mustYAML(t, dsa)
	quotes := validQuotesFile()
	quotes.Quotes[0].Quote = "Updated quote 1"
	changedFS["quotes.yaml"].Data = mustYAML(t, quotes)

	updatedBundle, err := LoadFS(changedFS)
	if err != nil {
		t.Fatalf("LoadFS(changed) error = %v", err)
	}
	if _, err := loader.Load(ctx, updatedBundle); err != nil {
		t.Fatalf("Load(changed) error = %v", err)
	}

	var topicTitle, quoteText string
	if err := testDB.Pool.QueryRow(ctx, "SELECT title FROM topics WHERE slug = 'arrays'").Scan(&topicTitle); err != nil {
		t.Fatalf("query topic title: %v", err)
	}
	if topicTitle != "Arrays Updated" {
		t.Fatalf("topic title = %q, want Arrays Updated", topicTitle)
	}
	if err := testDB.Pool.QueryRow(ctx, "SELECT quote FROM motivational_quotes WHERE day_of_year = 1").Scan(&quoteText); err != nil {
		t.Fatalf("query quote: %v", err)
	}
	if quoteText != "Updated quote 1" {
		t.Fatalf("quote = %q, want Updated quote 1", quoteText)
	}
	dsaDaysChanged, err := repo.ListScheduleDaysByTrack(ctx, models.TrackDSA)
	if err != nil {
		t.Fatalf("ListScheduleDaysByTrack(DSA) after change: %v", err)
	}
	if dsaDaysChanged[0].TopicID != firstDayBefore.TopicID {
		t.Fatal("content update changed day 1 topic ID")
	}
}

func TestLoaderRollsBackOnDatabaseError(t *testing.T) {
	testDB := testutil.NewMigratedDB(t)
	ctx := context.Background()

	_, err := testDB.Pool.Exec(ctx, `
		CREATE OR REPLACE FUNCTION test_fail_quote() RETURNS trigger AS $$
		BEGIN
			IF NEW.day_of_year = 366 THEN
				RAISE EXCEPTION 'forced test failure';
			END IF;
			RETURN NEW;
		END;
		$$ LANGUAGE plpgsql;
		CREATE TRIGGER test_fail_quote_trigger
			BEFORE INSERT OR UPDATE ON motivational_quotes
			FOR EACH ROW EXECUTE FUNCTION test_fail_quote();
	`)
	if err != nil {
		t.Fatalf("install failure trigger: %v", err)
	}

	bundle, err := LoadFS(validSeedMapFS(t))
	if err != nil {
		t.Fatalf("LoadFS() error = %v", err)
	}

	_, err = NewLoader(repositories.New(testDB.Pool)).Load(ctx, bundle)
	if err == nil {
		t.Fatal("Load() error = nil, want forced failure")
	}
	if !strings.Contains(err.Error(), "forced test failure") {
		t.Fatalf("Load() error = %v, want it to contain forced test failure", err)
	}

	for _, table := range []string{"subjects", "topics", "subtopics", "daily_schedules", "motivational_quotes", "schema_metadata"} {
		var count int64
		if err := testDB.Pool.QueryRow(ctx, "SELECT count(*) FROM "+table).Scan(&count); err != nil {
			t.Fatalf("count %s: %v", table, err)
		}
		if count != 0 {
			t.Fatalf("%s has %d rows after rollback, want 0", table, count)
		}
	}
}
