-- +goose Up
-- +goose StatementBegin
ALTER TABLE delivery
DROP CONSTRAINT IF EXISTS delivery_courier_id_key;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE delivery
    ADD CONSTRAINT delivery_courier_id_key UNIQUE (courier_id);
-- +goose StatementEnd