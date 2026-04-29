-- +goose Up
-- +goose StatementBegin
CREATE TABLE loms.available_stocks
(
    sku   INTEGER NOT NULL PRIMARY KEY,
    count BIGINT NOT NULL CHECK (count >= 0)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS loms.available_stocks;
-- +goose StatementEnd
