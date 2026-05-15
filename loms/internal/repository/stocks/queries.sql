-- name: InsertStock :exec
INSERT INTO loms.stocks (sku, amount)
VALUES (sqlc.arg(sku), sqlc.arg(amount))
ON CONFLICT (sku)
DO UPDATE SET amount = EXCLUDED.amount;

-- name: GetStock :one
INSERT INTO loms.stocks (sku, amount)
VALUES (sqlc.arg(sku), 0)
ON CONFLICT (sku) DO UPDATE
SET amount = loms.stocks.amount
RETURNING sku, amount;