-- +goose Up
-- +goose StatementBegin
CREATE TABLE loms.stocks
(
    sku    INTEGER NOT NULL PRIMARY KEY,
    amount INTEGER NOT NULL CHECK (amount >= 0)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS loms.stocks;
-- +goose StatementEnd