-- +goose Up
-- +goose StatementBegin
CREATE TABLE readings (
    name VARCHAR(255) NOT NULL,
    timestamp timestamp NOT NULL,
    temperature FLOAT8 NOT NULL
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS readings;
-- +goose StatementEnd
