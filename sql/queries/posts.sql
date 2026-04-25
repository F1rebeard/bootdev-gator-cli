-- name: CreatePost :exec
INSERT INTO posts (id, created_at, updated_at, title, url, description, published_at, feed_id)
VALUES ($1, $2, $3, $4, $5,$6, $7, $8)
ON CONFLICT (url) DO NOTHING;

-- name: GetPostsForUser :many
WITH feed_ids_for_user AS (
    SELECT feed_follows.feed_id FROM feed_follows
    WHERE user_id = (SELECT users.id FROM users WHERE users.name = $1)
)
SELECT id, created_at, updated_at, title, url, description, published_at, feed_id
FROM posts
WHERE feed_id IN (SELECT feed_id FROM feed_ids_for_user)
ORDER BY updated_at DESC, created_at DESC
LIMIT $2;