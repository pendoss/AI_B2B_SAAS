-- Начальная схема wbsite. Модель — «архитектура MVP» (27.10) с поправками сверки 12.11:
-- токен WB хранится в [vault] (таблицы larek_vault_* создаёт либа), здесь его нет.
-- Ключи — UUIDv7, генерируются в приложении.
-- Три слоя контента: данные маркетплейса (пишет только синхронизация),
-- правки продавца (пишет только админка), опубликованные версии (неизменяемы).

-- +goose Up

-- Аккаунт ---------------------------------------------------------------

CREATE TABLE workspaces (
    id          uuid PRIMARY KEY,
    name        text NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE sessions (
    id            uuid PRIMARY KEY,
    workspace_id  uuid NOT NULL REFERENCES workspaces (id) ON DELETE CASCADE,
    token_hash    bytea NOT NULL UNIQUE,            -- SHA-256 случайного токена из cookie
    user_agent    text,
    created_at    timestamptz NOT NULL DEFAULT now(),
    expires_at    timestamptz NOT NULL
);
CREATE INDEX sessions_workspace_idx ON sessions (workspace_id);

-- Подключение маркетплейса. Сам токен — в vault (space api/wb, subject workspace:<id>),
-- там же last4, категории и срок. Здесь — только то, по чему ищем пространство.
CREATE TABLE marketplace_connections (
    id                  uuid PRIMARY KEY,
    workspace_id        uuid NOT NULL REFERENCES workspaces (id) ON DELETE CASCADE,
    marketplace         text NOT NULL CHECK (marketplace IN ('wb')),
    is_sandbox          boolean NOT NULL,
    external_seller_id  text NOT NULL,              -- sid из JWT токена WB
    status              text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'expired', 'revoked')),
    created_at          timestamptz NOT NULL DEFAULT now(),
    UNIQUE (marketplace, is_sandbox, external_seller_id),
    UNIQUE (id, workspace_id)
);

-- Медиа -----------------------------------------------------------------

CREATE TABLE media_assets (
    id             uuid PRIMARY KEY,
    workspace_id   uuid NOT NULL REFERENCES workspaces (id) ON DELETE CASCADE,
    origin         text NOT NULL CHECK (origin IN ('wb', 'upload')),
    kind           text NOT NULL DEFAULT 'photo' CHECK (kind IN ('photo', 'video')),
    source_url     text,                            -- для фото WB; пусто у загрузок
    sha256         bytea,                           -- пусто до зеркалирования
    s3_key         text,
    mime           text,
    width          integer,
    height         integer,
    bytes          bigint,
    mirror_status  text NOT NULL DEFAULT 'pending' CHECK (mirror_status IN ('pending', 'done', 'failed')),
    created_at     timestamptz NOT NULL DEFAULT now(),
    UNIQUE (id, workspace_id),
    UNIQUE (workspace_id, source_url),
    UNIQUE (workspace_id, sha256),
    CHECK (origin <> 'wb' OR source_url IS NOT NULL)
);

-- Данные маркетплейса (пишет только синхронизация) -----------------------

CREATE TABLE products (
    id                 uuid PRIMARY KEY,
    workspace_id       uuid NOT NULL,
    connection_id      uuid NOT NULL,
    external_id        bigint NOT NULL,             -- nmID
    group_id           bigint,                      -- imtID (склейка)
    vendor_code        text,
    title              text NOT NULL,
    brand              text,
    subject            text,
    description        text,
    characteristics    jsonb NOT NULL DEFAULT '[]',
    source_updated_at  timestamptz,
    source_hash        bytea NOT NULL,
    status             text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'archived')),
    created_at         timestamptz NOT NULL DEFAULT now(),
    updated_at         timestamptz NOT NULL DEFAULT now(),
    UNIQUE (id, workspace_id),
    UNIQUE (connection_id, external_id),
    FOREIGN KEY (connection_id, workspace_id) REFERENCES marketplace_connections (id, workspace_id) ON DELETE CASCADE
);
CREATE INDEX products_workspace_status_idx ON products (workspace_id, status);
CREATE INDEX products_group_idx ON products (connection_id, group_id);

CREATE TABLE product_media (
    product_id       uuid NOT NULL,
    asset_id         uuid NOT NULL,
    workspace_id     uuid NOT NULL,
    source_position  integer NOT NULL,
    removed_at       timestamptz,                   -- пропало из карточки на WB
    PRIMARY KEY (product_id, asset_id),
    FOREIGN KEY (product_id, workspace_id) REFERENCES products (id, workspace_id) ON DELETE CASCADE,
    FOREIGN KEY (asset_id, workspace_id) REFERENCES media_assets (id, workspace_id) ON DELETE CASCADE
);
CREATE INDEX product_media_asset_idx ON product_media (asset_id);

CREATE TABLE reviews (
    id                 uuid PRIMARY KEY,
    workspace_id       uuid NOT NULL,
    product_id         uuid NOT NULL,
    external_id        text NOT NULL,
    rating             smallint NOT NULL CHECK (rating BETWEEN 1 AND 5),
    text               text,
    pros               text,
    cons               text,
    author_name        text,
    answer_text        text,
    matching_size      text,
    created_at_source  timestamptz NOT NULL,
    imported_at        timestamptz NOT NULL DEFAULT now(),
    UNIQUE (id, workspace_id),
    UNIQUE (workspace_id, external_id),
    FOREIGN KEY (product_id, workspace_id) REFERENCES products (id, workspace_id) ON DELETE CASCADE
);
CREATE INDEX reviews_product_created_idx ON reviews (product_id, created_at_source DESC);

CREATE TABLE review_media (
    review_id     uuid NOT NULL,
    asset_id      uuid NOT NULL,
    workspace_id  uuid NOT NULL,
    position      integer NOT NULL,
    PRIMARY KEY (review_id, asset_id),
    FOREIGN KEY (review_id, workspace_id) REFERENCES reviews (id, workspace_id) ON DELETE CASCADE,
    FOREIGN KEY (asset_id, workspace_id) REFERENCES media_assets (id, workspace_id) ON DELETE CASCADE
);

CREATE TABLE sync_runs (
    id             uuid PRIMARY KEY,
    connection_id  uuid NOT NULL REFERENCES marketplace_connections (id) ON DELETE CASCADE,
    kind           text NOT NULL CHECK (kind IN ('cards', 'reviews')),
    status         text NOT NULL CHECK (status IN ('running', 'done', 'failed')),
    cursor         jsonb,
    started_at     timestamptz NOT NULL DEFAULT now(),
    finished_at    timestamptz,
    added          integer NOT NULL DEFAULT 0,
    updated        integer NOT NULL DEFAULT 0,
    archived       integer NOT NULL DEFAULT 0,
    failed         integer NOT NULL DEFAULT 0,
    errors         jsonb NOT NULL DEFAULT '[]',
    raw_s3_prefix  text
);
CREATE INDEX sync_runs_connection_idx ON sync_runs (connection_id, started_at DESC);

-- Правки продавца (пишет только админка; синхронизация сюда не пишет — БП-4) --

-- Нет строки = товар скрыт и без правок (К-5).
CREATE TABLE product_overrides (
    product_id          uuid PRIMARY KEY REFERENCES products (id) ON DELETE CASCADE,
    is_visible          boolean NOT NULL DEFAULT false,
    position            integer,
    title               text,
    description         text CHECK (char_length(description) <= 5000),
    description_source  text NOT NULL DEFAULT 'wb' CHECK (description_source IN ('wb', 'custom')),
    badges              jsonb NOT NULL DEFAULT '[]',
    updated_at          timestamptz NOT NULL DEFAULT now()
);

-- Нет строк = все фото WB в исходном порядке.
CREATE TABLE product_media_layout (
    product_id    uuid NOT NULL,
    asset_id      uuid NOT NULL,
    workspace_id  uuid NOT NULL,
    position      integer NOT NULL,
    is_visible    boolean NOT NULL DEFAULT true,
    PRIMARY KEY (product_id, asset_id),
    FOREIGN KEY (product_id, workspace_id) REFERENCES products (id, workspace_id) ON DELETE CASCADE,
    FOREIGN KEY (asset_id, workspace_id) REFERENCES media_assets (id, workspace_id) ON DELETE CASCADE
);

-- Нет строки = pending (не показывается), если правило в sites.settings не говорит иное.
-- Текст отзыва не меняется никогда (БП-5): админка пишет только сюда.
CREATE TABLE review_moderation (
    review_id     uuid PRIMARY KEY REFERENCES reviews (id) ON DELETE CASCADE,
    status        text NOT NULL CHECK (status IN ('pending', 'shown', 'hidden')),
    is_pinned     boolean NOT NULL DEFAULT false,
    position      integer,
    moderated_at  timestamptz NOT NULL DEFAULT now(),
    CHECK (NOT is_pinned OR status = 'shown')
);
CREATE INDEX review_moderation_status_idx ON review_moderation (status);

CREATE TABLE sites (
    id                    uuid PRIMARY KEY,
    workspace_id          uuid NOT NULL REFERENCES workspaces (id) ON DELETE CASCADE,
    slug                  text NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9]([a-z0-9-]{1,28})[a-z0-9]$'),
    title                 text NOT NULL,
    theme                 jsonb NOT NULL DEFAULT '{}',
    capabilities          jsonb NOT NULL DEFAULT '{}',
    settings              jsonb NOT NULL DEFAULT '{}',
    status                text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published', 'unpublished')),
    published_version_id  uuid,
    created_at            timestamptz NOT NULL DEFAULT now(),
    updated_at            timestamptz NOT NULL DEFAULT now(),
    CHECK ((status = 'draft') = (published_version_id IS NULL))
);
CREATE INDEX sites_workspace_idx ON sites (workspace_id);

CREATE TABLE pages (
    id              uuid PRIMARY KEY,
    site_id         uuid NOT NULL REFERENCES sites (id) ON DELETE CASCADE,
    kind            text NOT NULL CHECK (kind IN ('catalog', 'product', 'custom')),
    path            text NOT NULL,
    title           text NOT NULL,
    blocks          jsonb NOT NULL DEFAULT '[]',     -- конфиг wbsite.page/1, без data
    schema_version  integer NOT NULL DEFAULT 1,
    updated_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (site_id, path)
);
CREATE UNIQUE INDEX pages_site_kind_uniq ON pages (site_id, kind) WHERE kind IN ('catalog', 'product');

-- Публикация (неизменяемые снапшоты) -------------------------------------

CREATE TABLE site_versions (
    id          uuid PRIMARY KEY,
    site_id     uuid NOT NULL REFERENCES sites (id) ON DELETE CASCADE,
    number      integer NOT NULL,
    manifest    jsonb NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (site_id, number),
    UNIQUE (site_id, id)
);

CREATE TABLE site_version_products (
    version_id  uuid NOT NULL REFERENCES site_versions (id) ON DELETE CASCADE,
    nm_id       bigint NOT NULL,
    doc         jsonb NOT NULL,
    PRIMARY KEY (version_id, nm_id)
);

ALTER TABLE sites
    ADD CONSTRAINT sites_published_version_fk
    FOREIGN KEY (id, published_version_id) REFERENCES site_versions (site_id, id);

-- +goose StatementBegin
CREATE FUNCTION forbid_update() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'table % is immutable', TG_TABLE_NAME;
END;
$$;
-- +goose StatementEnd

CREATE TRIGGER site_versions_immutable BEFORE UPDATE ON site_versions
    FOR EACH ROW EXECUTE FUNCTION forbid_update();
CREATE TRIGGER site_version_products_immutable BEFORE UPDATE ON site_version_products
    FOR EACH ROW EXECUTE FUNCTION forbid_update();

-- +goose Down
DROP TABLE IF EXISTS site_version_products, site_versions, pages, sites,
    review_moderation, product_media_layout, product_overrides, sync_runs,
    review_media, reviews, product_media, products, media_assets,
    marketplace_connections, sessions, workspaces CASCADE;
DROP FUNCTION IF EXISTS forbid_update();
