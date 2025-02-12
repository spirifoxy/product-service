-- name: UpsertProductRating :exec
INSERT INTO product_ratings (
    product_id,
    average_rating,
    updated_at
) VALUES (
    $1, $2, $3
) ON CONFLICT (product_id) DO UPDATE
SET average_rating = EXCLUDED.average_rating,
    updated_at = EXCLUDED.updated_at;
