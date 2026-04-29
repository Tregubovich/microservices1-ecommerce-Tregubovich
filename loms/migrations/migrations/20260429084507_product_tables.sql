-- +goose Up
-- +goose StatementBegin
CREATE TABLE loms.products
(
    sku   INTEGER NOT NULL PRIMARY KEY,
    name  VARCHAR NOT NULL,
    price INTEGER NOT NULL CHECK (price > 0)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS loms.products;
-- +goose StatementEnd