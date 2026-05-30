-- name: CreateFeed :one
INSERT INTO feeds (id, name, url, user_id, created_at, updated_at) 
VALUES (
  $1,
  $2,
  $3,
  $4,
  $5,
  $6
)
RETURNING *;

-- name: GetFeeds :many
SELECT feeds.id, feeds.name, feeds.url, users.name AS username
FROM feeds
INNER JOIN users
  ON feeds.user_id = users.id;

-- name: GetFeed :one
SELECT * FROM feeds WHERE url = $1 LIMIT 1;