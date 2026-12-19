# wbsite-storefront

Лендинг продукта и витрины продавцов (Next.js standalone, `engine = "node"`), prod — `https://wbsite.larek.tech`.
Витрины пока по пути `/s/<slug>`; режим `<slug>.wbsite.larek.tech` включится, когда edge и larek-paas научатся wildcard второго уровня.

```bash
pnpm install
pnpm dev                  # http://localhost:3000
pnpm build && cp -R .next/static .next/standalone/.next/ && pnpm start  # прод-сборка, порт из PORT; без cp нет стилей и скриптов
```
