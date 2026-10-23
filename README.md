# ai-b2b-saas

AI B2B SaaS на платформе larek.tech. В репозитории два сервиса larek:

| Каталог | Сервис | Engine | prod-адрес (без `domain`) |
|---|---|---|---|
| `/` | `ai-b2b-saas` — Go API | `golang` | `https://larek.tech/api/ai-b2b-saas` |
| `web/` | `ai-b2b-saas-web` — React SPA | `static` | `https://larek.tech/ai-b2b-saas-web` |

Каркас сгенерирован `larek service new --local` (стеки `go` с postgres и `react`).

## Локально

```bash
go run ./cmd/api        # API на :8080
curl 'localhost:8080/calc?op=add&a=2&b=3'   # {"op":"add","a":2,"b":3,"result":5}
go test ./...

cd web
pnpm install
pnpm dev                # SPA на http://localhost:5173
pnpm test
```

Postgres объявлен в `app.toml` как `[dependencies.db]` — в поде строка подключения
приходит в `DB_DB_URL`. Локально её пишет `larek dev up` в `.env.local`.
Схема БД — `schema.sql`, миграции — `migrations/` (`larek migrate diff <name>`).

## Платформа

Манифесты и Dockerfile генерирует `larek` из каждого `app.toml`:

```bash
larek manifests --env prod app.toml
larek manifests --env prod web/app.toml
```

CI-шаблоны в `.forgejo/workflows/` рассчитаны на один `app.toml` в репо
(`head -1`) и сейчас собирают только Go API — для релиза `web/` их нужно перевести
на цикл по сервисам.
