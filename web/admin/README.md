# wbsite-admin

Кабинет продавца wbsite (React SPA, `engine = "static"`), prod — `https://wbsite-admin.larek.tech`.
Адрес API выбирается по `location.host` в `src/shared/api/config.ts`. Обзор репозитория — корневой `README.md`.

Код — в `src`: `app/` — каркас, `features/<раздел>/` — экран со своими хуками, стилями и тестами, `shared/` — общее для нескольких разделов.

```bash
pnpm install
pnpm dev        # http://localhost:5173, /api/wbsite-api проксируется на API :8080
pnpm test
pnpm build
```

Интерфейс — на `@larek/ui`. Он стоит по прямому адресу архива: метаданные scoped-пакета edge не отдаёт, `pnpm add` падает.
Обновить кит — поправить версию в адресе в `package.json` и выполнить `pnpm install`.
