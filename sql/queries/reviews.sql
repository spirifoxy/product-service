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
SELECT AVG(rating) as average_rating
FROM reviews
WHERE product_id = $1;
