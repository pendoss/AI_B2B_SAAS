# [ПРЕЗЕНТАЦИЯ](https://github.com/pendoss/AI_B2B_SAAS/blob/main/final.pdf)



# wbsite



Сервис для продавцов Wildberries: продавец вставляет токен WB, сервис импортирует карточки и отзывы,
продавец модерирует контент в кабинете и публикует витрину для внешней рекламы. Покупка остаётся на WB.

Архитектура — [docs/architecture.md](docs/architecture.md): модули, контракты между ними, прототип. Открытые долги — [docs/tech-debt.md](docs/tech-debt.md).

## Сервисы

| Каталог | Сервис larek | Engine | prod |
|---|---|---|---|
| `/` | `wbsite-api` — API + воркер `jobs` | `golang` | `https://wbsite-api.larek.tech` |
| `web/admin/` | `wbsite-admin` — кабинет продавца | `static` (SPA) | `https://wbsite-admin.larek.tech` |
| `web/storefront/` | `wbsite-storefront` — лендинг и витрины | `node` (Next.js) | `https://wbsite.larek.tech`, витрины `/s/<slug>` |

## Локально

Нужны `larek`, Go 1.27, Node 22 и pnpm через `corepack enable` (версия — в `package.json`).

API и воркер читают `.env.local`, его генерирует и перезаписывает `larek dev up`. Свои значения — в `.env.override`
по шаблону `.env.override.example`, до `larek dev up`: он дописывает их в `.env.local`. Для запуска они не обязательны:
без ключей S3 недоступна только загрузка картинок, `WB_DEV_TOKEN` нужен только живому тесту `internal/gateway/wb`.

Каждая команда — в своей вкладке, из корня репозитория:

```bash
# перед larek dev — kube-context должен смотреть на 127.0.0.1 (colima), не на homelab
kubectl config view --minify -o jsonpath='{.clusters[0].cluster.server}'; echo

larek dev up                      # postgres + OpenBao dev, .env.local, миграции; держит сессию, Ctrl+C удаляет и базу
STOREFRONT_BASE=http://localhost:3000 go run ./cmd/api   # :8080; ссылки «Открыть витрину» — на локальную витрину
go run ./cmd/worker/jobs          # импорт карточек и отзывов, публикация витрины

cd web/admin && pnpm install && pnpm dev          # :5173
cd web/storefront && pnpm install && pnpm dev     # :3000, /s/<slug>; API — SVC_WBSITE_API_URL, по умолчанию :8080
```

Проверка: `localhost:8080/readyz` и `localhost:3000/s/demo` — демо-магазин API создаёт при старте.
Новые миграции на уже поднятую базу (`localhost:5432`) — `larek migrate up --local`, затем перезапустить API.

## Тесты

```bash
go vet ./... && go test ./...
larek test                        # интеграционные, на одноразовых зависимостях; kube-context проверь, как выше
cd web/admin && pnpm test
cd web/storefront && pnpm lint && pnpm test
```

Блоки витрины и превью конструктора — один код, `web/storefront/blocks` (в кабинете — ссылка `web/admin/blocks`).
Что они выглядят одинаково, проверяют скриншотные тесты. Нужен `pnpm install` в `web/admin` и `web/storefront`;
`pnpm dev` витрины останови — сборка пишет в ту же `.next`. API и база не нужны:

```bash
cd web/visual && pnpm install && pnpm exec playwright install chromium
pnpm build && pnpm test           # сборки кабинета и витрины, затем сравнение на эталонах testdata/pages
```

## Правила

- Ручки API — только через `api/schema.yaml` → `go generate ./internal/api/...` и `pnpm gen:api` в `web/admin`; `server.gen.go` и `schema.d.ts` не правятся руками.
- Схема БД — goose-миграции в `migrations/` (`larek migrate new <имя>`), только расширяющие изменения в одном релизе.
- `app.toml` проверяется рендером: `larek manifests --env prod <файл>` (не `larek validate`).
- Токены продавцов — только `[vault]`; секреты сервиса — `[secrets]` + `larek secret set`.

## Релизы

Merge в `main` выкатывает в prod все три сервиса одной версией `v0.0.<коммитов>` (`.forgejo/workflows/release-prod.yml`).
staging — Actions → release-staging с любой ветки. Откат — Actions → rollback, сервис выбирается полем `app`.
