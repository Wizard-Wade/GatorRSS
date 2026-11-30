-- name: CreatePost :one
INSERT INTO posts (id, created_at, updated_at, title, url, description, published_at, feed_id)
VALUES (
	$1,
	NOW(), 
	$2,
	$3, 
	$4, 
	$5, 
	$6, 
	$7
)

RETURNING *;

-- name: GetPostsByUser :many
WITH user_feeds AS (
	SELECT feed_id 
	FROM feed_follows
	WHERE feed_follows.user_id = $1
)

SELECT * 
FROM posts
INNER JOIN user_feeds ON posts.feed_id = user_feeds.feed_id
ORDER BY posts.published_at DESC
limit $2;

-- name: ContainsURL :one
SELECT COUNT(*) FROM posts WHERE posts.url = $1; 
