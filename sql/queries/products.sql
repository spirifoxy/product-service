-- name: GetProductByID :one
SELECT 
    sqlc.embed(p),
    COALESCE(pr.average_rating, 0.0) as average_rating
FROM products p
LEFT JOIN product_ratings pr ON p.id = pr.product_id
WHERE p.id = $1;

-- name: ListProducts :many
SELECT 
    sqlc.embed(p),
    COALESCE(pr.average_rating, 0.0) as average_rating
FROM products p
LEFT JOIN product_ratings pr ON p.id = pr.product_id
ORDER BY p.id
LIMIT $1 OFFSET $2;

-- name: CreateProduct :one
INSERT INTO products (
    name,
    description,
    price_cents
) VALUES (
    $1, $2, $3
) RETURNING *;

-- name: UpdateProduct :one
UPDATE products
SET name = COALESCE(sqlc.narg('name'), name),
    description = COALESCE(sqlc.narg('description'), description),
    price_cents = COALESCE(sqlc.narg('price_cents')::bigint, price_cents),
    updated_at = $2
WHERE id = $1
RETURNING sqlc.embed(products),
    (SELECT COALESCE(average_rating, 0.0)
    FROM product_ratings pr
    WHERE pr.product_id = products.id) as average_rating;

-- name: DeleteProduct :execrows
DELETE FROM products
WHERE id = $1;
