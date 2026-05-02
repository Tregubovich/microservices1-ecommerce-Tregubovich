-- name: Create :exec
INSERT INTO loms.orders (id, user_id, status)
VALUES (sqlc.arg(id), sqlc.arg(user_id), sqlc.arg(status)::loms.order_status)
RETURNING id, user_id, status, created_at, updated_at;

-- name: AddItem :exec
INSERT INTO loms.items (order_id, sku, amount)
VALUES (sqlc.arg(order_id), sqlc.arg(sku), sqlc.arg(amount));

-- name: Get :one
SELECT id, user_id, status, created_at, updated_at
FROM loms.orders
WHERE id = sqlc.arg(id);

-- name: GetForUpdate :one
SELECT id, user_id, status, created_at, updated_at
FROM loms.orders
WHERE id = sqlc.arg(id) FOR UPDATE;

-- name: ListItems :many
SELECT sku, amount
FROM loms.items
WHERE order_id = $1;

-- name: UpdateStatus :exec
UPDATE loms.orders
SET status     = sqlc.arg(status)::loms.order_status,
    updated_at = sqlc.arg(updated_at)
WHERE id = sqlc.arg(id);