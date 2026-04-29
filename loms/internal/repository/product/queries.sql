-- name: Create :exec
INSERT INTO loms.products (sku, name, price)
VALUES ($1, $2, $3);

-- name: Get :one
SELECT sku, name, price FROM loms.products WHERE sku = $1;