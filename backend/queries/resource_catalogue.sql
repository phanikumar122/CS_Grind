-- name: EnsureResourceCategory :exec
INSERT INTO resource_categories(name,slug,display_order)
VALUES ($1,$2,$3) ON CONFLICT DO NOTHING;

-- name: InsertCatalogueResource :exec
INSERT INTO resources(title,url,normalized_url,url_hash,description,category_id,metadata,
 approval_status,source,approved_at,last_checked_at,last_http_status)
SELECT sqlc.arg(title),sqlc.arg(url),sqlc.arg(normalized_url),sqlc.arg(url_hash),
 sqlc.arg(description),rc.id,sqlc.arg(metadata)::jsonb,'APPROVED','ADMIN',now(),
 sqlc.arg(last_checked_at)::timestamptz,200
FROM resource_categories rc WHERE rc.slug = sqlc.arg(category_slug)
ON CONFLICT (url_hash) DO NOTHING;

-- name: GetResourceForCatalogue :one
SELECT id,approval_status,deleted_at FROM resources WHERE url_hash = $1;

-- name: BindCatalogueResource :exec
INSERT INTO resource_topics(resource_id,topic_id,subtopic_id)
VALUES ($1,$2,$3) ON CONFLICT DO NOTHING;
