-- name: Create :exec
INSERT INTO loms.orders (id, user_id, status)
VALUES ($1, $2, $3)
RETURNING id, user_id, status, created_at, updated_at;

-- name: AddItem :exec
INSERT INTO loms.items (order_id, sku, amount)
VALUES ($1, $2, $3);

-- name: Get :one
SELECT id, user_id, status, created_at, updated_at
FROM loms.orders
WHERE id = $1;

-- name: ListItems :many
SELECT sku, amount
FROM loms.items
WHERE order_id = $1;

-- name: UpdateStatus :exec
UPDATE loms.orders
SET status     = $2,
    updated_at = $3
WHERE id = $1;