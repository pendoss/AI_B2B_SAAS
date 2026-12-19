-- Отзывы склеенных карточек: WB показывает их у всех вариантов (общий imtID = group_id), а пишет к одному.
-- Представление даёт товару его самого и варианты из той же склейки. Данные не меняются.

-- +goose Up
CREATE VIEW product_siblings AS
SELECT id AS product_id, id AS sibling_id, workspace_id FROM products
UNION ALL
SELECT p.id, s.id, p.workspace_id
FROM products p
JOIN products s ON s.connection_id = p.connection_id AND s.group_id = p.group_id AND s.id <> p.id
WHERE p.group_id > 0; -- 0 — склейки нет

-- +goose Down
DROP VIEW product_siblings;
