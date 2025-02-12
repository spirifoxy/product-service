-- name: GetReviewsByProductID :many
SELECT * FROM reviews
WHERE product_id = $1
ORDER BY created_at DESC
LIMIT $2
OFFSET $3;

-- name: CreateReview :one
INSERT INTO reviews (
    product_id,
    first_name,
    last_name,
    text,
    rating
) VALUES (
    $1, $2, $3, $4, $5
) RETURNING *;

-- name: CalculateProductRating :one
SELECT COALESCE(AVG(rating), 0.0)::float8 as average_rating
FROM reviews
WHERE product_id = $1;

-- name: UpdateReview :one
UPDATE reviews
SET first_name = COALESCE(sqlc.narg('first_name'), first_name),
    last_name = COALESCE(sqlc.narg('last_name'), last_name),
    text = COALESCE(sqlc.narg('text'), text),
    rating = COALESCE(sqlc.narg('rating'), rating),
    updated_at = $2
WHERE id = $1
RETURNING *;

-- name: DeleteReview :one
DELETE FROM reviews
WHERE id = $1
RETURNING *;
