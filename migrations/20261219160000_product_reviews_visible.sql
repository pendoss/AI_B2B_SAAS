-- Отзывы товара на витрине: показываются сразу, продавец выключает их у товара целиком
-- или скрывает по одному (review_moderation). Только добавление колонки: прежний код её не видит.

-- +goose Up
ALTER TABLE product_overrides ADD COLUMN reviews_visible boolean NOT NULL DEFAULT true;

-- +goose Down
ALTER TABLE product_overrides DROP COLUMN reviews_visible;
