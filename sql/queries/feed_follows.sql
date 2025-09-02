-- name: CreateFeedFollow :one
WITH inserted AS (
    INSERT INTO feed_follows (id, created_at, updated_at, feed_id, user_id)
    VALUES (
        $1,
        $2,
        $3,
        $4,
        $5
    )
    RETURNING *
)
SELECT 
    inserted.*,
    u.name AS user_name,
    f.name AS feed_name
FROM inserted
JOIN users u ON inserted.user_id = u.id
JOIN feeds f ON inserted.feed_id = f.id;

-- name: UnFollowFeed :exec
DELETE FROM feed_follows
WHERE feed_id = $1 AND user_id = $2;

-- name: GetFeedFollowsForUser :many
SELECT ff.id, ff.created_at, ff.updated_at, ff.feed_id, ff.user_id, f.name as feed_name, f.url as feed_url, u.name as user_name
FROM feed_follows ff
JOIN feeds f ON ff.feed_id = f.id
JOIN users u ON ff.user_id = u.id
WHERE ff.user_id = $1
ORDER BY f.name;