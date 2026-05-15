-- +goose Up
-- +goose StatementBegin
CREATE SCHEMA IF NOT EXISTS loms;

CREATE TABLE loms.products
(
    sku   BIGSERIAL PRIMARY KEY,
    name  TEXT   NOT NULL CHECK (length(name) > 0),
    price BIGINT NOT NULL CHECK (price >= 0 AND price <= 4294967295)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS loms.products;
-- +goose StatementEnd