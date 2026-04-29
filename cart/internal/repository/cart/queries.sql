-- name: Add :exec
INSERT INTO cart.items (user_id, sku, amount, name, price)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (user_id, sku) DO UPDATE
    SET amount = cart.items.amount + EXCLUDED.amount,
        name   = EXCLUDED.name,
        price  = EXCLUDED.price;

-- name: Delete :exec
DELETE FROM cart.items
WHERE user_id = $1 AND sku = $2;

-- name: ListItems :many
SELECT user_id, sku, amount, name, price FROM cart.items
WHERE user_id = $1;