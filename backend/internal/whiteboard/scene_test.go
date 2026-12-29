package whiteboard

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestDefaultSceneIsValid(t *testing.T) {
	t.Parallel()
	if _, err := SanitizeScene(DefaultScene()); err != nil {
		t.Fatalf("DefaultScene() failed validation: %v", err)
	}
}

func TestSanitizeScene(t *testing.T) {
	t.Parallel()

	raw := []byte(`{
		"type":"excalidraw",
		"version":2,
		"source":"https://excalidraw.com",
		"elements":[
			{"id":"a","type":"rectangle","link":"https://example.com/lesson"},
			{"id":"b","type":"text","link":null},
			{"id":"c","type":"text","link":"mailto:me@example.com"}
		],
		"appState":{
			"viewBackgroundColor":"#fffdf8",
			"gridSize":20,
			"gridModeEnabled":true,
			"zoom":{"value":1.4},
			"collaborators":{},
			"openDialog":null
		},
		"files":{
			"file-1":{"id":"file-1","dataURL":"data:image/png;base64,iVBORw0KGgo="}
		}
	}`)

	out, err := SanitizeScene(raw)
	if err != nil {
		t.Fatalf("SanitizeScene() error = %v", err)
	}

	var parsed map[string]json.RawMessage
	if err := json.Unmarshal(out, &parsed); err != nil {
		t.Fatalf("output is not JSON: %v", err)
	}
	for _, key := range []string{"type", "version", "elements", "appState", "files"} {
		if _, ok := parsed[key]; !ok {
			t.Errorf("output missing %q", key)
		}
	}
	if _, ok := parsed["source"]; ok {
		t.Error("source should not be persisted")
	}

	var appState map[string]json.RawMessage
	if err := json.Unmarshal(parsed["appState"], &appState); err != nil {
		t.Fatalf("appState: %v", err)
	}
	if _, ok := appState["viewBackgroundColor"]; !ok {
		t.Error("viewBackgroundColor was dropped")
	}
	if _, ok := appState["collaborators"]; ok {
		t.Error("collaborators should be stripped from appState")
	}
	if _, ok := appState["openDialog"]; ok {
		t.Error("openDialog should be stripped from appState")
	}
	if _, ok := appState["zoom"]; ok {
		t.Error("zoom is not in the appState allow-list")
	}

	var elements []map[string]any
	if err := json.Unmarshal(parsed["elements"], &elements); err != nil || len(elements) != 3 {
		t.Fatalf("elements = %v, err=%v; want 3", elements, err)
	}
}

func TestSanitizeSceneDefaultsAndNulls(t *testing.T) {
	t.Parallel()

	out, err := SanitizeScene([]byte(`{"elements":null}`))
	if err == nil {
		t.Fatal("elements:null accepted")
	}
	_ = out

	out, err = SanitizeScene([]byte(`{"type":"","elements":[],"appState":null,"files":null}`))
	if err != nil {
		t.Fatalf("SanitizeScene() error = %v", err)
	}
	var parsed struct {
		Type     string                     `json:"type"`
		Version  int                        `json:"version"`
		Elements []any                      `json:"elements"`
		AppState map[string]json.RawMessage `json:"appState"`
		Files    map[string]json.RawMessage `json:"files"`
	}
	if err := json.Unmarshal(out, &parsed); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if parsed.Type != "excalidraw" || parsed.Version != 2 {
		t.Errorf("type/version = %q/%d, want excalidraw/2", parsed.Type, parsed.Version)
	}
	if parsed.Elements == nil || len(parsed.Elements) != 0 {
		t.Errorf("elements = %#v, want empty array", parsed.Elements)
	}
	if parsed.AppState == nil || parsed.Files == nil {
		t.Error("appState/files should normalize to empty objects, not null")
	}
}

func TestSanitizeSceneRejectsInvalidInput(t *testing.T) {
	t.Parallel()

	tooManyElements := make([]string, MaxSceneElements+1)
	for i := range tooManyElements {
		tooManyElements[i] = `{}`
	}
	tooManyFiles := make(map[string]any, MaxSceneFiles+1)
	for i := 0; i < MaxSceneFiles+1; i++ {
		tooManyFiles[fmt.Sprintf("f%d", i)] = map[string]any{"dataURL": "data:image/png;base64,AA=="}
	}
	tooManyFilesJSON, _ := json.Marshal(tooManyFiles)

	tests := []struct {
		name string
		raw  []byte
		want string
	}{
		{name: "empty", raw: []byte("  "), want: "scene is required"},
		{name: "not json", raw: []byte("{nope"), want: "scene must be a JSON object"},
		{name: "array root", raw: []byte(`[]`), want: "scene must be a JSON object"},
		{name: "unknown top-level field", raw: []byte(`{"script":"alert(1)"}`), want: "unsupported field"},
		{name: "wrong type", raw: []byte(`{"type":"other"}`), want: `scene.type must be "excalidraw"`},
		{name: "non-string type", raw: []byte(`{"type":5}`), want: "scene.type must be a string"},
		{name: "bad version", raw: []byte(`{"version":0}`), want: "scene.version must be a positive integer"},
		{name: "fractional version", raw: []byte(`{"version":2.5}`), want: "scene.version must be a positive integer"},
		{name: "elements object", raw: []byte(`{"elements":{}}`), want: "scene.elements must be an array"},
		{name: "elements null", raw: []byte(`{"elements":null}`), want: "scene.elements must be an array"},
		{name: "element scalar", raw: []byte(`{"elements":[1]}`), want: "must be an object"},
		{name: "element null", raw: []byte(`{"elements":[null]}`), want: "must be an object"},
		{name: "javascript link", raw: []byte(`{"elements":[{"link":"javascript:alert(1)"}]}`), want: "scene.elements[0].link must use http, https, or mailto"},
		{name: "data link", raw: []byte(`{"elements":[{"link":"data:text/html,<h1>x</h1>"}]}`), want: "must use http, https, or mailto"},
		{name: "relative link", raw: []byte(`{"elements":[{"link":"/dashboard"}]}`), want: "must use http, https, or mailto"},
		{name: "link wrong type", raw: []byte(`{"elements":[{"link":123}]}`), want: "scene.elements[0].link must be a string"},
		{name: "appState array", raw: []byte(`{"appState":[]}`), want: "scene.appState must be an object"},
		{name: "files array", raw: []byte(`{"files":[]}`), want: "scene.files must be an object"},
		{name: "file scalar", raw: []byte(`{"files":{"f":1}}`), want: "must be an object"},
		{name: "file non-image data url", raw: []byte(`{"files":{"f":{"dataURL":"data:text/html;base64,PHNjcmlwdD4="}}}`), want: "must be an image data URL"},
		{name: "file javascript data url", raw: []byte(`{"files":{"f":{"dataURL":"javascript:alert(1)"}}}`), want: "must be an image data URL"},
		{name: "too many elements", raw: []byte(`{"elements":[` + strings.Join(tooManyElements, ",") + `]}`), want: "too many elements"},
		{name: "too many files", raw: []byte(`{"files":` + string(tooManyFilesJSON) + `}`), want: "too many files"},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := SanitizeScene(tt.raw)
			if err == nil {
				t.Fatalf("SanitizeScene() error = nil, want %q", tt.want)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %q, want substring %q", err.Error(), tt.want)
			}
		})
	}
}

func TestSanitizeSceneSizeLimit(t *testing.T) {
	t.Parallel()
	raw := bytes.Repeat([]byte("{"), MaxSceneBytes+1)
	if _, err := SanitizeScene(raw); err == nil || !strings.Contains(err.Error(), "5 MB limit") {
		t.Fatalf("oversize error = %v", err)
	}
}
