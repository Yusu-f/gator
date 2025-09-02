-- name: CreateFeed :one
INSERT INTO feeds (id, created_at, updated_at, url, user_id, name)
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6
)
RETURNING *;

-- name: GetFeedByURL :one
SELECT * FROM feeds
WHERE url = $1;

-- name: GetFeeds :many
SELECT f.id, f.created_at, f.updated_at, f.url, f.user_id, f.name, u.name as user_name
FROM feeds f
JOIN users u ON f.user_id = u.id
ORDER BY f.name;

-- name: MarkFeedFetched :exec
UPDATE feeds SET last_fetched_at = NOW(), updated_at = NOW() WHERE id = $1;

-- name: GetNextFeedToFetch :one
SELECT * FROM feeds
ORDER BY last_fetched_at ASC NULLS FIRST
LIMIT 1;