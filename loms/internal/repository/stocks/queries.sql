-- name: Set :exec
INSERT INTO loms.available_stocks (sku, count)
VALUES ($1, $2)
ON CONFLICT (sku) DO UPDATE SET count = EXCLUDED.count;

-- name: Get :one
SELECT count FROM loms.available_stocks WHERE sku = $1;

-- name: Reserve :execrows
UPDATE loms.available_stocks
SET count = count - $2
WHERE sku = $1
  AND count >= $2;

-- name: Release :execrows
UPDATE loms.available_stocks
SET count = count + $2
WHERE sku = $1;