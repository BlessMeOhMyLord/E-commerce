-- name: InsertProduct :one
INSERT INTO loms.products (name, price)
VALUES (sqlc.arg(name), sqlc.arg(price))
RETURNING sku, name, price;

-- name: GetProduct :one
SELECT sku, name, price FROM loms.products
WHERE sku = sqlc.arg(sku);