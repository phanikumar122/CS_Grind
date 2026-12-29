// Package whiteboard validates and sanitizes Excalidraw scene documents before
// they are stored. It never renders or executes scene content.
package whiteboard

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
)

const (
	MaxSceneBytes    = 5 << 20 // 5 MiB
	MaxSceneElements = 10000
	MaxSceneFiles    = 100
)

var defaultScene = []byte(`{"type":"excalidraw","version":2,"elements":[],"appState":{},"files":{}}`)

// DefaultScene returns a fresh copy of the empty Excalidraw scene.
func DefaultScene() []byte {
	return append([]byte(nil), defaultScene...)
}

var allowedTopLevel = map[string]struct{}{
	"type": {}, "version": {}, "source": {}, "elements": {}, "appState": {}, "files": {},
}

var allowedAppState = map[string]struct{}{
	"viewBackgroundColor": {},
	"gridSize":            {},
	"gridStep":            {},
	"gridModeEnabled":     {},
}

// SanitizeScene validates an Excalidraw scene and returns a compact JSON object
// containing only supported top-level fields, allowed appState keys, and
// validated elements/files. Unknown top-level fields and appState keys are
// handled strictly/removed respectively.
func SanitizeScene(raw []byte) ([]byte, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil, errors.New("scene is required")
	}
	if len(raw) > MaxSceneBytes {
		return nil, fmt.Errorf("scene exceeds the %d MB limit", MaxSceneBytes>>20)
	}

	var top map[string]json.RawMessage
	if err := json.Unmarshal(raw, &top); err != nil || top == nil {
		return nil, errors.New("scene must be a JSON object")
	}
	for key := range top {
		if _, ok := allowedTopLevel[key]; !ok {
			return nil, fmt.Errorf("scene contains unsupported field %q", key)
		}
	}

	sceneType := "excalidraw"
	if v, ok := top["type"]; ok {
		var s string
		if err := json.Unmarshal(v, &s); err != nil {
			return nil, errors.New("scene.type must be a string")
		}
		if s != "" && s != "excalidraw" {
			return nil, errors.New(`scene.type must be "excalidraw"`)
		}
	}

	version := 2
	if v, ok := top["version"]; ok {
		if err := json.Unmarshal(v, &version); err != nil || version < 1 {
			return nil, errors.New("scene.version must be a positive integer")
		}
	}

	elementsRaw := json.RawMessage("[]")
	if v, ok := top["elements"]; ok {
		elementsRaw = v
	}
	trimmedElements := bytes.TrimSpace(elementsRaw)
	if len(trimmedElements) == 0 || trimmedElements[0] != '[' {
		return nil, errors.New("scene.elements must be an array")
	}
	var elements []json.RawMessage
	if err := json.Unmarshal(elementsRaw, &elements); err != nil {
		return nil, errors.New("scene.elements must be an array")
	}
	if len(elements) > MaxSceneElements {
		return nil, fmt.Errorf("scene contains too many elements (max %d)", MaxSceneElements)
	}
	for i, element := range elements {
		var obj map[string]json.RawMessage
		if err := json.Unmarshal(element, &obj); err != nil || obj == nil {
			return nil, fmt.Errorf("scene.elements[%d] must be an object", i)
		}
		if linkRaw, ok := obj["link"]; ok {
			trimmed := bytes.TrimSpace(linkRaw)
			if !bytes.Equal(trimmed, []byte("null")) {
				var link string
				if err := json.Unmarshal(linkRaw, &link); err != nil {
					return nil, fmt.Errorf("scene.elements[%d].link must be a string", i)
				}
				if link != "" && !validLink(link) {
					return nil, fmt.Errorf("scene.elements[%d].link must use http, https, or mailto", i)
				}
			}
		}
	}
	if elements == nil {
		elements = []json.RawMessage{}
	}
	sanitizedElements, err := json.Marshal(elements)
	if err != nil {
		return nil, errors.New("scene.elements could not be encoded")
	}

	sanitizedAppState := json.RawMessage("{}")
	if v, ok := top["appState"]; ok && !isJSONNull(v) {
		var appState map[string]json.RawMessage
		if err := json.Unmarshal(v, &appState); err != nil || appState == nil {
			return nil, errors.New("scene.appState must be an object")
		}
		filtered := make(map[string]json.RawMessage)
		for key, value := range appState {
			if _, allowed := allowedAppState[key]; allowed {
				filtered[key] = value
			}
		}
		sanitizedAppState, err = json.Marshal(filtered)
		if err != nil {
			return nil, errors.New("scene.appState could not be encoded")
		}
	}

	sanitizedFiles := json.RawMessage("{}")
	if v, ok := top["files"]; ok && !isJSONNull(v) {
		var files map[string]json.RawMessage
		if err := json.Unmarshal(v, &files); err != nil || files == nil {
			return nil, errors.New("scene.files must be an object")
		}
		if len(files) > MaxSceneFiles {
			return nil, fmt.Errorf("scene contains too many files (max %d)", MaxSceneFiles)
		}
		for id, fileRaw := range files {
			var fileObj map[string]json.RawMessage
			if err := json.Unmarshal(fileRaw, &fileObj); err != nil || fileObj == nil {
				return nil, fmt.Errorf("scene.files[%q] must be an object", id)
			}
			if dataURLRaw, ok := fileObj["dataURL"]; ok {
				var dataURL string
				if err := json.Unmarshal(dataURLRaw, &dataURL); err != nil || !strings.HasPrefix(dataURL, "data:image/") {
					return nil, fmt.Errorf("scene.files[%q].dataURL must be an image data URL", id)
				}
			}
		}
		sanitizedFiles = v
	}

	out := struct {
		Type     string          `json:"type"`
		Version  int             `json:"version"`
		Elements json.RawMessage `json:"elements"`
		AppState json.RawMessage `json:"appState"`
		Files    json.RawMessage `json:"files"`
	}{
		Type:     sceneType,
		Version:  version,
		Elements: sanitizedElements,
		AppState: sanitizedAppState,
		Files:    sanitizedFiles,
	}
	encoded, err := json.Marshal(out)
	if err != nil {
		return nil, errors.New("scene could not be encoded")
	}
	return encoded, nil
}

func isJSONNull(raw json.RawMessage) bool {
	return bytes.Equal(bytes.TrimSpace(raw), []byte("null"))
}

func validLink(link string) bool {
	u, err := url.Parse(link)
	if err != nil {
		return false
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "https":
		return u.Host != ""
	case "mailto":
		return u.Opaque != "" || u.Path != ""
	default:
		return false
	}
}
