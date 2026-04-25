-- name: CreateFeedFollow :one
WITH inserted_feed_follow AS (
    INSERT INTO feed_follows (id, created_at, updated_at, user_id, feed_id)
    VALUES ($1, $2, $3, $4, $5)
    RETURNING *
)
SELECT
    isf.*,
    f.name as feed_name,
    u.name as user_name
FROM inserted_feed_follow isf
INNER JOIN feeds f ON isf.feed_id = f.id
INNER JOIN users u ON isf.user_id = u.id;

-- name: GetFeedFollowForUser :many
SELECT
    f.name as feed_name
FROM feed_follows ff
INNER JOIN users u ON ff.user_id = u.id
INNER JOIN feeds f ON ff.feed_id = f.id
WHERE u.name = $1;

-- name: DeleteFeedFollowForUser :execresult
DELETE FROM feed_follows
WHERE feed_id = (SELECT id FROM feeds WHERE url = $1)
AND user_id = (SELECT id FROM users WHERE users.name = $2);