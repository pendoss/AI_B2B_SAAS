# ai-b2b-saas-web

React SPA (стартер-калькулятор) на платформе larek.tech — второй сервис репозитория,
`web/app.toml` (engine=static). Обзор репозитория — в корневом `README.md`.

## Локально

```bash
pnpm install
pnpm dev        # http://localhost:5173
pnpm test       # vitest
pnpm build      # → dist/
```

## Релизы

- **prod** — автоматически при слиянии в `main` (версия `v0.0.<кол-во коммитов>`).
- **staging** — вручную с любой ветки: Actions → **release-staging** (`workflow_dispatch`).

CI: `.forgejo/workflows/`. Образ (nginx + SPA fallback) и манифесты генерирует
`larekctl` из `app.toml`.
