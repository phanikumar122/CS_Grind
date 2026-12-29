package repositories

import (
	"context"
	"csgrind/backend/internal/db/sqlc"
	"github.com/google/uuid"
	"time"
)

type CatalogueResource struct {
	Title, URL, NormalizedURL, URLHash, Description, Category string
	Metadata                                                  []byte
	CheckedAt                                                 time.Time
}

func (s *Store) EnsureResourceCategory(ctx context.Context, name, slug string, order int16) error {
	return s.q.EnsureResourceCategory(ctx, sqlc.EnsureResourceCategoryParams{Name: name, Slug: slug, DisplayOrder: order})
}

// InsertCatalogueResource preserves every existing row, including moderation
// decisions and manual edits. It never restores or auto-approves a conflict.
func (s *Store) InsertCatalogueResource(ctx context.Context, r CatalogueResource) (uuid.UUID, bool, error) {
	err := s.q.InsertCatalogueResource(ctx, sqlc.InsertCatalogueResourceParams{Title: r.Title, Url: r.URL, NormalizedUrl: r.NormalizedURL, UrlHash: r.URLHash, Description: r.Description, CategorySlug: r.Category, Metadata: r.Metadata, LastCheckedAt: timestampParam(r.CheckedAt)})
	if err != nil {
		return uuid.Nil, false, err
	}
	row, err := s.q.GetResourceForCatalogue(ctx, r.URLHash)
	if err != nil {
		return uuid.Nil, false, err
	}
	return row.ID, row.ApprovalStatus == sqlc.ResourceApprovalStatusAPPROVED && !row.DeletedAt.Valid, nil
}
func (s *Store) BindCatalogueResource(ctx context.Context, resourceID, topicID uuid.UUID, subtopicID *uuid.UUID) error {
	return s.q.BindCatalogueResource(ctx, sqlc.BindCatalogueResourceParams{ResourceID: resourceID, TopicID: topicID, SubtopicID: subtopicID})
}
