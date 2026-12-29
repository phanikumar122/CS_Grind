package services

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"

	"csgrind/backend/internal/apperr"
	"csgrind/backend/internal/repositories"
	"csgrind/backend/internal/testutil"
)

func testScene(t *testing.T, link string) []byte {
	t.Helper()
	scene := `{"type":"excalidraw","version":2,"elements":[{"id":"e1","type":"text","text":"heap","link":"` + link + `"}],"appState":{"viewBackgroundColor":"#ffffff","collaborators":{}},"files":{}}`
	return []byte(scene)
}

func TestWhiteboardCRUDAndOwnership(t *testing.T) {
	testDB := testutil.NewMigratedDB(t)
	ctx := context.Background()
	store := repositories.New(testDB.Pool)
	fixture := testutil.SeedMinimalCurriculum(t, testDB.Pool)
	userA := testutil.CreateUser(t, testDB.Pool, "a@example.com")
	userB := testutil.CreateUser(t, testDB.Pool, "b@example.com")
	svc := NewWhiteboardService(store)

	// Create with a topic only: subject is derived automatically.
	board, err := svc.Create(ctx, userA, CreateWhiteboardInput{Title: "  Array Notes  ", TopicID: &fixture.DSATopic})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if board.Title != "Array Notes" || board.SceneVersion != 1 {
		t.Fatalf("created board = %+v", board)
	}
	if board.SubjectID == nil || *board.SubjectID != fixture.DSASubject {
		t.Fatalf("SubjectID = %v, want derived %s", board.SubjectID, fixture.DSASubject)
	}
	if board.TopicID == nil || *board.TopicID != fixture.DSATopic {
		t.Fatalf("TopicID = %v", board.TopicID)
	}
	var scene map[string]any
	if err := json.Unmarshal(board.Scene, &scene); err != nil {
		t.Fatalf("default scene invalid: %v", err)
	}

	// Ownership: B cannot see or load A's board.
	itemsB, err := svc.List(ctx, userB, ListWhiteboardsInput{})
	if err != nil || len(itemsB) != 0 {
		t.Fatalf("user B list = %v, %v; want empty", itemsB, err)
	}
	_, err = svc.Get(ctx, userB, board.ID)
	requireAppError(t, err, 404, apperr.CodeNotFound)

	// List/filter/search for A.
	items, err := svc.List(ctx, userA, ListWhiteboardsInput{SubjectID: &fixture.DSASubject, TopicID: &fixture.DSATopic, Search: "array"})
	if err != nil || len(items) != 1 {
		t.Fatalf("filtered list = %v, %v; want 1", items, err)
	}
	if items[0].SubjectName == nil || *items[0].SubjectName != "Data Structures & Algorithms" {
		t.Fatalf("summary subject name = %v", items[0].SubjectName)
	}
	empty, err := svc.List(ctx, userA, ListWhiteboardsInput{Search: "no-such-title"})
	if err != nil || len(empty) != 0 {
		t.Fatalf("search miss = %v, %v", empty, err)
	}

	// Update scene, title, and associations; appState is sanitized.
	updated, err := svc.Update(ctx, userA, board.ID, UpdateWhiteboardInput{
		Title:           "Array Notes v2",
		TopicID:         &fixture.DSATopic,
		SubtopicID:      &fixture.DSASubtopic,
		Scene:           testScene(t, "https://example.com/arrays"),
		ExpectedVersion: 1,
	})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if updated.SceneVersion != 2 || updated.Title != "Array Notes v2" {
		t.Fatalf("updated board = %+v", updated)
	}
	if updated.SubjectID == nil || *updated.SubjectID != fixture.DSASubject {
		t.Fatalf("updated subject = %v", updated.SubjectID)
	}
	var storedScene map[string]json.RawMessage
	if err := json.Unmarshal(updated.Scene, &storedScene); err != nil {
		t.Fatalf("stored scene: %v", err)
	}
	if strings.Contains(string(updated.Scene), "collaborators") {
		t.Fatalf("stored scene kept ephemeral appState: %s", updated.Scene)
	}
	if !strings.Contains(string(updated.Scene), "https://example.com/arrays") {
		t.Fatalf("stored scene lost element link: %s", updated.Scene)
	}

	// Stale version is rejected with the current version.
	_, err = svc.Update(ctx, userA, board.ID, UpdateWhiteboardInput{
		Title: "stale", Scene: testScene(t, "https://example.com"), ExpectedVersion: 1,
	})
	conflict := requireAppError(t, err, 409, apperr.CodeWBVersionConflict)
	if details, ok := conflict.Details.(map[string]any); !ok || details["current_version"] != 2 {
		t.Fatalf("conflict details = %#v", conflict.Details)
	}

	// User B cannot update or delete A's board.
	_, err = svc.Update(ctx, userB, board.ID, UpdateWhiteboardInput{Title: "hijack", Scene: testScene(t, "https://example.com"), ExpectedVersion: 2})
	requireAppError(t, err, 404, apperr.CodeNotFound)
	err = svc.Delete(ctx, userB, board.ID)
	requireAppError(t, err, 404, apperr.CodeNotFound)

	// Invalid scene and invalid associations do not change the row.
	_, err = svc.Update(ctx, userA, board.ID, UpdateWhiteboardInput{Title: "bad", Scene: testScene(t, "javascript:alert(1)"), ExpectedVersion: 2})
	fields := validationFields(t, err)
	if _, ok := fields["scene"]; !ok {
		t.Fatalf("expected scene validation error, got %v", fields)
	}
	loaded, err := svc.Get(ctx, userA, board.ID)
	if err != nil || loaded.SceneVersion != 2 {
		t.Fatalf("failed update changed board: %+v, %v", loaded, err)
	}

	_, err = svc.Create(ctx, userA, CreateWhiteboardInput{Title: "bad link", TopicID: &fixture.DSATopic, SubtopicID: &fixture.CoreSubtopic})
	fields = validationFields(t, err)
	if _, ok := fields["subtopic_id"]; !ok {
		t.Fatalf("expected subtopic_id validation error, got %v", fields)
	}
	_, err = svc.Create(ctx, userA, CreateWhiteboardInput{Title: "orphan subtopic", SubtopicID: &fixture.DSASubtopic})
	fields = validationFields(t, err)
	if _, ok := fields["topic_id"]; !ok {
		t.Fatalf("expected topic_id required error, got %v", fields)
	}
	_, err = svc.Create(ctx, userA, CreateWhiteboardInput{Title: "mismatch", SubjectID: &fixture.CoreSubject, TopicID: &fixture.DSATopic})
	fields = validationFields(t, err)
	if _, ok := fields["subject_id"]; !ok {
		t.Fatalf("expected subject_id mismatch error, got %v", fields)
	}
	missingTopic := uuid.New()
	_, err = svc.Create(ctx, userA, CreateWhiteboardInput{Title: "missing", TopicID: &missingTopic})
	fields = validationFields(t, err)
	if _, ok := fields["topic_id"]; !ok {
		t.Fatalf("expected topic_id not found error, got %v", fields)
	}

	// Options expose the curriculum tree for pickers.
	options, err := svc.Options(ctx)
	if err != nil {
		t.Fatalf("Options() error = %v", err)
	}
	if len(options) != 2 {
		t.Fatalf("options subjects = %d, want 2", len(options))
	}
	if len(options[0].Topics) != 1 || len(options[0].Topics[0].Subtopics) != 1 {
		t.Fatalf("options tree = %+v", options[0])
	}

	// Delete own board.
	if err := svc.Delete(ctx, userA, board.ID); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	_, err = svc.Get(ctx, userA, board.ID)
	requireAppError(t, err, 404, apperr.CodeNotFound)
}

func TestWhiteboardValidation(t *testing.T) {
	testDB := testutil.NewMigratedDB(t)
	ctx := context.Background()
	store := repositories.New(testDB.Pool)
	userID := testutil.CreateUser(t, testDB.Pool, "wb@example.com")
	svc := NewWhiteboardService(store)

	_, err := svc.Create(ctx, userID, CreateWhiteboardInput{Title: "   "})
	fields := validationFields(t, err)
	if _, ok := fields["title"]; !ok {
		t.Fatalf("missing title validation: %v", fields)
	}
	longTitle := strings.Repeat("a", 161)
	_, err = svc.Create(ctx, userID, CreateWhiteboardInput{Title: longTitle})
	fields = validationFields(t, err)
	if _, ok := fields["title"]; !ok {
		t.Fatalf("missing long title validation: %v", fields)
	}

	// No curriculum in a fresh DB: associations fail cleanly.
	missing := uuid.New()
	_, err = svc.Create(ctx, userID, CreateWhiteboardInput{Title: "Subject only", SubjectID: &missing})
	fields = validationFields(t, err)
	if _, ok := fields["subject_id"]; !ok {
		t.Fatalf("missing subject validation: %v", fields)
	}

	// Empty create works without curriculum and list search length is bounded.
	board, err := svc.Create(ctx, userID, CreateWhiteboardInput{Title: "Scratchpad"})
	if err != nil {
		t.Fatalf("Create(scratchpad) error = %v", err)
	}
	if board.SubjectID != nil || board.TopicID != nil || board.SubtopicID != nil {
		t.Fatalf("unexpected associations: %+v", board)
	}
	_, err = svc.List(ctx, userID, ListWhiteboardsInput{Search: strings.Repeat("x", 101)})
	fields = validationFields(t, err)
	if _, ok := fields["q"]; !ok {
		t.Fatalf("missing search validation: %v", fields)
	}

	_, err = svc.Update(ctx, userID, board.ID, UpdateWhiteboardInput{Title: "No scene", ExpectedVersion: 1})
	fields = validationFields(t, err)
	if _, ok := fields["scene"]; !ok {
		t.Fatalf("missing scene validation: %v", fields)
	}
	_, err = svc.Update(ctx, userID, board.ID, UpdateWhiteboardInput{Title: "Bad version", Scene: testScene(t, "https://example.com"), ExpectedVersion: 0})
	fields = validationFields(t, err)
	if _, ok := fields["expected_version"]; !ok {
		t.Fatalf("missing expected_version validation: %v", fields)
	}

	// The failed updates did not change the board.
	loaded, err := svc.Get(ctx, userID, board.ID)
	if err != nil || loaded.SceneVersion != 1 {
		t.Fatalf("board changed after failed validations: %+v, %v", loaded, err)
	}
}
