-- +goose Up
-- +goose StatementBegin
CREATE SCHEMA IF NOT EXISTS cart;

CREATE TABLE cart.items
(
    user_id BIGINT  NOT NULL,
    sku     INTEGER NOT NULL,
    amount  INTEGER NOT NULL CHECK (amount > 0),
    name    VARCHAR NOT NULL,
    price   INTEGER NOT NULL CHECK (price > 0),

    PRIMARY KEY (user_id, sku)
);

CREATE INDEX idx_items_user_id ON cart.items USING HASH (user_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS cart.idx_items_user_id;
DROP TABLE IF EXISTS cart.items;
-- +goose StatementEnd
