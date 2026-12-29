package resourcecatalogue

import (
	"csgrind/backend/internal/repositories"
	"csgrind/backend/internal/seed"
	"csgrind/backend/internal/testutil"
	"csgrind/backend/seeds"
	"encoding/json"
	"testing"
)

func TestEmbeddedCatalogueCoversCurriculum(t *testing.T) {
	c, err := Embedded()
	if err != nil {
		t.Fatal(err)
	}
	bundle, err := seed.LoadFS(seeds.FS)
	if err != nil {
		t.Fatal(err)
	}
	topics := make(map[string]bool)
	video := 0
	for _, r := range c.Resources {
		if r.Kind == "video" {
			video++
		}
	}
	for _, b := range c.Bindings {
		if b.Subtopic == "" {
			topics[b.Subject+":"+b.Topic] = true
		}
	}
	count := 0
	for _, file := range bundle.Curriculum {
		for _, subject := range file.Subjects {
			for _, topic := range subject.Topics {
				count++
				if !topics[subject.Code+":"+topic.Slug] {
					t.Errorf("uncovered topic %s:%s", subject.Code, topic.Slug)
				}
			}
		}
	}
	if count != 106 || len(topics) != count || video < 20 {
		t.Fatalf("coverage topics=%d maps=%d videos=%d", count, len(topics), video)
	}
}
func TestCatalogueRejectsInvalidURLsAndBindings(t *testing.T) {
	for _, url := range []string{"http://example.com", "https://localhost/a", "https://127.0.0.1/a", "https://internal/a", "https://user:pass@example.com/a", "javascript:alert(1)", "https://example.com:8080/a"} {
		if _, err := NormalizeURL(url); err == nil {
			t.Errorf("accepted %s", url)
		}
	}
	normalized, err := NormalizeURL("https://Example.com/docs?v=1&utm_source=test#section")
	if err != nil || normalized != "https://example.com/docs?v=1#section" {
		t.Fatalf("normalized=%s err=%v", normalized, err)
	}
	c, _ := Embedded()
	c.Bindings[0].Resources = append(c.Bindings[0].Resources, "missing")
	if c.Validate() == nil {
		t.Fatal("accepted unresolved resource")
	}
}
func TestLoadCatalogueIdempotentlyPreservesModeration(t *testing.T) {
	db := testutil.NewMigratedDB(t)
	store := repositories.New(db.Pool)
	bundle, err := seed.LoadFS(seeds.FS)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := seed.NewLoader(store).Load(t.Context(), bundle); err != nil {
		t.Fatal(err)
	}
	c, err := Embedded()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Load(t.Context(), store, c); err != nil {
		t.Fatal(err)
	}
	var resources, links int
	if err := db.Pool.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM resources),(SELECT count(*) FROM resource_topics)`).Scan(&resources, &links); err != nil {
		t.Fatal(err)
	}
	if resources != len(c.Resources) {
		t.Fatalf("resource count=%d want %d", resources, len(c.Resources))
	}
	if _, err := Load(t.Context(), store, c); err != nil {
		t.Fatal(err)
	}
	var resources2, links2 int
	if err := db.Pool.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM resources),(SELECT count(*) FROM resource_topics)`).Scan(&resources2, &links2); err != nil {
		t.Fatal(err)
	}
	if resources2 != resources || links2 != links {
		t.Fatal("non-idempotent catalogue load")
	}
	roadmap, err := store.Schedules().ListRoadmap(t.Context(), 2028)
	if err != nil {
		t.Fatal(err)
	}
	if len(roadmap) != 366 {
		t.Fatal("leap roadmap lost")
	}
	for _, day := range roadmap {
		if day.DSA == nil || day.Core == nil || len(day.DSA.Resources) == 0 || len(day.Core.Resources) == 0 {
			t.Fatalf("missing day %d resources", day.DayNumber)
		}
	}
	// Every published binding resolves and exact references remain scoped.
	exact := false
	for _, r := range roadmap[57].Core.Resources {
		if r.Scope == "subtopic" {
			exact = true
		}
	}
	if !exact {
		t.Fatal("expected SQL window-function daily references")
	}
	for _, r := range roadmap[59].Core.Resources {
		if r.Title == "Window functions" && r.Scope == "subtopic" {
			t.Fatal("wrong day's exact link leaked into leap review")
		}
	}
	// Manual title and approval decisions survive a reload.
	if _, err := db.Pool.Exec(t.Context(), `UPDATE resources SET title='Manual edit', approval_status='PENDING' WHERE id=(SELECT id FROM resources ORDER BY id LIMIT 1)`); err != nil {
		t.Fatal(err)
	}
	summary, err := Load(t.Context(), store, c)
	if err != nil {
		t.Fatal(err)
	}
	if summary.Skipped != 1 {
		t.Fatalf("moderation skipped=%d", summary.Skipped)
	}
	var preserved int
	if err := db.Pool.QueryRow(t.Context(), `SELECT count(*) FROM resources WHERE title='Manual edit' AND approval_status='PENDING'`).Scan(&preserved); err != nil || preserved != 1 {
		t.Fatal("manual moderation overwritten")
	}
	// Invalid mapping fails before writing any new data.
	data, _ := json.Marshal(c)
	bad, _ := Parse(data)
	bad.Bindings[0].Topic = "missing-topic"
	if _, err := Load(t.Context(), store, bad); err == nil {
		t.Fatal("accepted unknown curriculum topic")
	}
}

func TestResourceScopeAndVisibility(t *testing.T) {
	db := testutil.NewMigratedDB(t)
	store := repositories.New(db.Pool)
	fixture := testutil.SeedMinimalCurriculum(t, db.Pool)
	fixture.InsertDay(t, db.Pool, 1)
	fixture.InsertDay(t, db.Pool, 2)
	// A second day's subtopic is distinct, even though it shares a parent topic.
	if _, err := db.Pool.Exec(t.Context(), `WITH second AS (INSERT INTO subtopics(topic_id,title,slug) VALUES ($1,'Other day','other-day') RETURNING id) UPDATE daily_schedules SET subtopic_id=(SELECT id FROM second) WHERE track='DSA' AND day_number=2`, fixture.DSATopic); err != nil {
		t.Fatal(err)
	}
	embedded, err := Embedded()
	if err != nil {
		t.Fatal(err)
	}
	c := Catalogue{Version: 1, Resources: embedded.Resources[:3], Bindings: []Binding{{Subject: "DSA", Topic: "arrays", Resources: []string{embedded.Resources[0].Key}}, {Subject: "DSA", Topic: "arrays", Subtopic: "traversal", Resources: []string{embedded.Resources[0].Key, embedded.Resources[1].Key, embedded.Resources[2].Key}}}}
	if _, err := Load(t.Context(), store, c); err != nil {
		t.Fatal(err)
	}
	roadmap, err := store.Schedules().ListRoadmap(t.Context(), 2027)
	if err != nil {
		t.Fatal(err)
	}
	if len(roadmap[0].DSA.Resources) != 3 || len(roadmap[1].DSA.Resources) != 1 {
		t.Fatalf("daily references leaked: first=%d second=%d", len(roadmap[0].DSA.Resources), len(roadmap[1].DSA.Resources))
	}
	// The common resource linked both ways appears once and keeps daily scope.
	for _, r := range roadmap[0].DSA.Resources {
		if r.Scope != "subtopic" {
			t.Fatal("daily scope lost")
		}
	}
	today, err := store.Schedules().ListResourcesForSchedule(t.Context(), fixture.DSATopic, fixture.DSASubtopic)
	if err != nil || len(today) != 3 {
		t.Fatalf("dashboard resources=%d err=%v", len(today), err)
	}
	for _, r := range today {
		if r.Scope != "subtopic" {
			t.Fatal("dashboard daily reference scope missing")
		}
	}
	if _, err := db.Pool.Exec(t.Context(), `UPDATE resources SET approval_status='PENDING' WHERE title=$1`, c.Resources[1].Title); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Pool.Exec(t.Context(), `UPDATE resources SET deleted_at=now() WHERE title=$1`, c.Resources[2].Title); err != nil {
		t.Fatal(err)
	}
	roadmap, err = store.Schedules().ListRoadmap(t.Context(), 2027)
	if err != nil || len(roadmap[0].DSA.Resources) != 1 || len(roadmap[1].DSA.Resources) != 1 {
		t.Fatal("hidden resources exposed in roadmap")
	}
	today, err = store.Schedules().ListResourcesForSchedule(t.Context(), fixture.DSATopic, fixture.DSASubtopic)
	if err != nil || len(today) != 1 {
		t.Fatal("hidden resources exposed on dashboard")
	}
}
