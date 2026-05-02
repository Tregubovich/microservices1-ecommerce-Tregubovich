-- name: Create :exec
INSERT INTO loms.products (sku, name, price)
VALUES (sqlc.arg(sku), sqlc.arg(name), sqlc.arg(price));

-- name: Get :one
SELECT sku, name, price FROM loms.products WHERE sku = sqlc.arg(sku);