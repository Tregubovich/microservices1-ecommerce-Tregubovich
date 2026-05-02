-- name: Set :exec
INSERT INTO loms.available_stocks (sku, count)
VALUES (sqlc.arg(sku), sqlc.arg(count))
ON CONFLICT (sku) DO UPDATE SET count = EXCLUDED.count;

-- name: Get :one
SELECT count AS amount FROM loms.available_stocks WHERE sku = sqlc.arg(sku);

-- name: Reserve :execrows
UPDATE loms.available_stocks
SET count = count - sqlc.arg(amount)
WHERE sku = sqlc.arg(sku)
  AND count >= sqlc.arg(amount);

-- name: Release :execrows
UPDATE loms.available_stocks
SET count = count + sqlc.arg(amount)
WHERE sku = sqlc.arg(sku);