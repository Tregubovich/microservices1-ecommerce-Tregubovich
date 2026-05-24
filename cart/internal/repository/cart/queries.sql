-- name: Add :exec
INSERT INTO cart.items (user_id, sku, amount, name, price)
VALUES (sqlc.arg(user_id), sqlc.arg(sku), sqlc.arg(amount), sqlc.arg(name), sqlc.arg(price))
ON CONFLICT (user_id, sku) DO UPDATE
    SET amount = cart.items.amount + EXCLUDED.amount,
        name   = EXCLUDED.name,
        price  = EXCLUDED.price;

-- name: Delete :exec
DELETE FROM cart.items
WHERE user_id = sqlc.arg(user_id) AND sku = sqlc.arg(sku);

-- name: Clear :exec
DELETE FROM cart.items
WHERE user_id = sqlc.arg(user_id);

-- name: ListItems :many
SELECT user_id, sku, amount, name, price FROM cart.items
WHERE user_id = sqlc.arg(user_id);