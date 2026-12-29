// Package resourcecatalogue loads the editorially mapped, checked public links.
// Availability checks happen offline, never in a student's page request.
package resourcecatalogue

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
	"time"

	"csgrind/backend/internal/repositories"
	"github.com/google/uuid"
)

//go:embed catalogue.json
var embedded []byte

type Resource struct {
	Key          string    `json:"key"`
	Title        string    `json:"title"`
	URL          string    `json:"url"`
	Provider     string    `json:"provider"`
	Kind         string    `json:"kind"`
	Author       string    `json:"author,omitempty"`
	Note         string    `json:"note,omitempty"`
	Description  string    `json:"description"`
	CheckedAt    time.Time `json:"checked_at"`
	Verification string    `json:"verification"`
	SourceTitle  string    `json:"source_title"`
}
type Binding struct {
	Subject   string   `json:"subject"`
	Topic     string   `json:"topic"`
	Subtopic  string   `json:"subtopic,omitempty"`
	Resources []string `json:"resources"`
}
type Catalogue struct {
	Version   int        `json:"version"`
	Resources []Resource `json:"resources"`
	Bindings  []Binding  `json:"bindings"`
}
type Summary struct{ Resources, Bindings, Skipped int }

func Embedded() (Catalogue, error) { return Parse(embedded) }
func Parse(data []byte) (Catalogue, error) {
	var catalogue Catalogue
	if len(data) > 5<<20 {
		return catalogue, errors.New("resource catalogue exceeds 5 MB")
	}
	if err := json.Unmarshal(data, &catalogue); err != nil {
		return catalogue, fmt.Errorf("parse resource catalogue: %w", err)
	}
	if err := catalogue.Validate(); err != nil {
		return catalogue, err
	}
	return catalogue, nil
}
func (c Catalogue) Validate() error {
	if c.Version != 1 || len(c.Resources) == 0 || len(c.Bindings) == 0 {
		return errors.New("resource catalogue is empty or has an unsupported version")
	}
	keys := make(map[string]bool)
	urls := make(map[string]bool)
	for _, r := range c.Resources {
		if r.Key == "" || keys[r.Key] || strings.TrimSpace(r.Title) == "" || len([]rune(r.Title)) > 300 || r.Provider == "" || r.SourceTitle == "" {
			return fmt.Errorf("invalid or duplicate resource %q", r.Key)
		}
		normalized, err := NormalizeURL(r.URL)
		if err != nil {
			return fmt.Errorf("resource %s: %w", r.Key, err)
		}
		if urls[normalized] {
			return fmt.Errorf("duplicate resource destination %s", r.Key)
		}
		urls[normalized] = true
		keys[r.Key] = true
		switch r.Kind {
		case "official", "article", "tutorial", "reference", "practice", "video":
		default:
			return fmt.Errorf("unknown resource kind %s", r.Kind)
		}
		if r.CheckedAt.IsZero() || r.CheckedAt.After(time.Now().Add(5*time.Minute)) {
			return fmt.Errorf("invalid check date for %s", r.Key)
		}
		if r.Kind == "video" {
			u, _ := url.Parse(r.URL)
			if u.Hostname() != "www.youtube.com" || u.Path != "/watch" || len(u.Query().Get("v")) != 11 || r.Verification != "youtube_oembed" || r.Author == "" {
				return fmt.Errorf("unverified video %s", r.Key)
			}
		} else if r.Verification != "http_content" {
			return fmt.Errorf("unverified article %s", r.Key)
		}
	}
	for _, b := range c.Bindings {
		if b.Subject == "" || b.Topic == "" || len(b.Resources) == 0 {
			return errors.New("empty resource binding")
		}
		seen := make(map[string]bool)
		for _, key := range b.Resources {
			if !keys[key] || seen[key] {
				return fmt.Errorf("invalid binding reference %s", key)
			}
			seen[key] = true
		}
	}
	return nil
}

// NormalizeURL preserves meaningful query parameters and fragments. Different
// documentation sections may be different learning resources. Tracking values
// are removed before a stable database identity is calculated.
func NormalizeURL(raw string) (string, error) {
	if strings.ContainsAny(raw, "\r\n\t ") || strings.Contains(raw, "\\") {
		return "", errors.New("resource URL contains whitespace")
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
		return "", errors.New("resource URL must be public HTTPS without credentials")
	}
	host := strings.ToLower(u.Hostname())
	if net.ParseIP(host) != nil || !strings.Contains(host, ".") || strings.HasSuffix(host, ".local") || strings.HasSuffix(host, ".internal") || host == "localhost" || (u.Port() != "" && u.Port() != "443") {
		return "", errors.New("resource URL must use a public hostname")
	}
	u.Scheme = "https"
	u.Host = host
	q := u.Query()
	for k := range q {
		if strings.HasPrefix(strings.ToLower(k), "utm_") || k == "si" || k == "fbclid" || k == "gclid" {
			q.Del(k)
		}
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func Load(ctx context.Context, store *repositories.Store, c Catalogue) (Summary, error) {
	if err := c.Validate(); err != nil {
		return Summary{}, err
	}
	if store == nil {
		return Summary{}, errors.New("resource loader needs a database")
	}
	var summary Summary
	err := store.InTx(ctx, func(tx *repositories.Store) error {
		options, err := tx.Schedules().ListCurriculumOptions(ctx)
		if err != nil {
			return err
		}
		topicIDs := make(map[string]uuid.UUID)
		subtopicIDs := make(map[string]uuid.UUID)
		for _, subject := range options {
			for _, topic := range subject.Topics {
				key := subject.Code + ":" + topic.Slug
				topicIDs[key] = topic.ID
				for _, subtopic := range topic.Subtopics {
					subtopicIDs[key+":"+subtopic.Slug] = subtopic.ID
				}
			}
		}
		// Resolve the complete mapping before writing any catalogue data.
		for _, b := range c.Bindings {
			key := b.Subject + ":" + b.Topic
			if _, ok := topicIDs[key]; !ok {
				return fmt.Errorf("resource topic not found: %s", key)
			}
			if b.Subtopic != "" {
				if _, ok := subtopicIDs[key+":"+b.Subtopic]; !ok {
					return fmt.Errorf("resource subtopic not found: %s:%s", key, b.Subtopic)
				}
			}
		}
		categories := []struct{ kind, name string }{{"official", "Official documentation"}, {"article", "Article"}, {"tutorial", "Tutorial"}, {"reference", "Reference"}, {"practice", "Practice and visualizations"}, {"video", "YouTube video"}}
		for i, category := range categories {
			if err := tx.EnsureResourceCategory(ctx, category.name, "learning-"+category.kind, int16(i)); err != nil {
				return err
			}
		}
		ids := make(map[string]uuid.UUID)
		for _, r := range c.Resources {
			normalized, _ := NormalizeURL(r.URL)
			digest := sha256.Sum256([]byte(normalized))
			metadata, err := json.Marshal(map[string]any{"catalogue": "curated-learning-v1", "provider": r.Provider, "kind": r.Kind, "author": r.Author, "note": r.Note, "verification": r.Verification, "source_title": r.SourceTitle})
			if err != nil {
				return err
			}
			id, visible, err := tx.InsertCatalogueResource(ctx, repositories.CatalogueResource{Title: r.Title, URL: r.URL, NormalizedURL: normalized, URLHash: hex.EncodeToString(digest[:]), Description: r.Description, Category: "learning-" + r.Kind, Metadata: metadata, CheckedAt: r.CheckedAt})
			if err != nil {
				return err
			}
			if !visible {
				summary.Skipped++
				continue
			}
			ids[r.Key] = id
			summary.Resources++
		}
		for _, b := range c.Bindings {
			key := b.Subject + ":" + b.Topic
			topicID := topicIDs[key]
			var subtopicID *uuid.UUID
			if b.Subtopic != "" {
				id := subtopicIDs[key+":"+b.Subtopic]
				subtopicID = &id
			}
			for _, key := range b.Resources {
				id, ok := ids[key]
				if !ok {
					continue
				}
				if err := tx.BindCatalogueResource(ctx, id, topicID, subtopicID); err != nil {
					return err
				}
				summary.Bindings++
			}
		}
		return nil
	})
	return summary, err
}
