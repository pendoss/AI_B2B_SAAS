# Архитектура wbsite

Документ описывает, из каких модулей состоит система, какие контракты между ними и какой сквозной сценарий реализован как архитектурный прототип. Подробное обоснование решений — в документах проекта «архитектура MVP» (27.10) и «сверка архитектуры с платформой larek» (12.11).

## 1. Декомпозиция

Система — три сервиса в одном репозитории и одна база. Бэкенд — модульный монолит на Go: API и воркер собираются из одного кода, модули общаются только через интерфейсы.

```mermaid
flowchart LR
  seller([Продавец]) --> admin[wbsite-admin<br/>React SPA]
  buyer([Покупатель]) --> store[wbsite-storefront<br/>Next.js]
  admin -- "REST /v1 (OpenAPI)" --> api[wbsite-api<br/>cmd/api]
  store -- "/public/v1 (опубликованные версии)" --> api
  api --> pg[(Postgres<br/>данные + очередь jobs)]
  worker[worker jobs<br/>cmd/worker/jobs] --> pg
  worker -- "content / feedbacks API" --> wb[(Wildberries API)]
  api -- "ping, seller-info" --> wb
  api & worker --> vault[(platform vault<br/>токены WB)]
```

### Слои бэкенда

| Слой | Пакеты | Отвечает за | Может зависеть от |
|---|---|---|---|
| Точки входа | `cmd/api`, `cmd/worker/jobs` | Сборка зависимостей, запуск HTTP-сервера и раннера задач | всех слоёв |
| HTTP | `internal/httpapi`, `internal/api/<operation>`, `internal/api` (генерируется), `internal/auth`, `internal/problem` | Роутинг по OpenAPI, сессия и CSRF, перевод ошибок в RFC 9457 | use case (через интерфейсы), `api` |
| Use case | `internal/usecase/session`, `internal/usecase/importer`, `internal/usecase/sites`, `internal/usecase/products`, `internal/usecase/publishing`, `internal/worker`, `internal/tasks` | Сценарии: вход по токену, импорт карточек, черновики страниц, видимость товаров, публикация и версии, выполнение задач | портов (интерфейсов), `gateway/wb` (типы), `slug` |
| Адаптеры | `internal/repository/{accounts,catalog,jobs,sites,overrides,publishing,media}`, `internal/tokens`, `internal/gateway/{wb,s3}` | SQL к Postgres, vault, HTTP к WB | `platform/go`, pgx, stdlib |
| Общие | `internal/slug`, `internal/blocks` | Чистые функции предметной области: slug, каталог блоков, проверка страницы, сборка отрисовываемого документа (`resolve.go`, эталоны `testdata/pages`) | stdlib |

Правило зависимостей: стрелки идут сверху вниз. Use case не знает про HTTP, pgx и vault, он видит только интерфейсы, которые объявляет сам. Адаптеры реализуют эти интерфейсы.

```mermaid
flowchart TB
  subgraph entry[Точки входа]
    cmdapi[cmd/api]
    cmdworker[cmd/worker/jobs]
  end
  subgraph http[HTTP]
    httpapi[httpapi]
    handlers[api/create_session · get_me · delete_session<br/>list_products · list_sync_runs]
    auth[auth]
  end
  subgraph uc[Use case]
    session[usecase/session]
    importer[usecase/importer]
    runner[worker]
    tasks[tasks]
  end
  subgraph adapters[Адаптеры]
    accounts[repository/accounts]
    catalog[repository/catalog]
    jobsrepo[repository/jobs]
    tokens[tokens]
    wbgw[gateway/wb]
  end
  cmdapi --> httpapi --> handlers --> session
  handlers --> catalog
  httpapi --> auth
  cmdworker --> runner --> jobsrepo
  cmdworker --> importer
  session --> tasks
  runner --> tasks
  session -.порт Accounts.-> accounts
  session -.порт TokenStore.-> tokens
  session -.порт Enqueuer.-> jobsrepo
  session -.фабрика клиента.-> wbgw
  importer -.порт Catalog.-> catalog
  importer -.порт TokenOpener.-> tokens
  importer -.фабрика клиента.-> wbgw
```

### Фронтенд

Кабинет (`web/admin/src`) разложен по разделам: `app/` — каркас, `features/<раздел>/` — экран раздела со своими хуками, стилями и тестами, `shared/` — только то, что нужно нескольким разделам. Компонент лежит в папке вместе со стилями и тестом. Пути кабинета в таблице — от `web/admin/src`.

| Модуль | Отвечает за |
|---|---|
| `shared/api` | Фасад над API: типы из `api/schema.yaml`, методы `me`, `login`, `logout`, `products`, `product`, `setVisible`, `setVisibleAll`, `setVisibleMany`, `site`, `updateSite`, `savePage`, `publish`, `job`, `versions`, `version`, `restoreVersion`, `unpublish`, `lastRun`, `sync`, единый разбор ответов; тексты ошибок для продавца — `errors.ts` |
| `features/builder` | Конструктор. `model/` — чистая модель страницы, реестр блоков, черновики; `canvas/` — холст и превью (`preview.ts` — данные черновика до ответа сервера, подписи вместо пустых полей, пометки продавцу); `palette/`, `fields/`, `json/`, `publish/` — части экрана |
| `@larek/ui`, `app/styles.css`, `*.module.css` | Интерфейс кабинета: кнопки, поля, списки, окна, меню, переключатели и уведомления — из кита `@larek/ui`; `styles.css` подключает его и добавляет токены; CSS-модуль рядом с компонентом — раскладка и то, чего в ките нет (холст, палитра, перетаскивание). На витрине кита нет |
| `web/admin/blocks` | Символическая ссылка на `web/storefront/blocks`: холст рисует блоки кодом витрины |
| `features/products` | Список и карточка товара, отзывы, обновление с WB. `model/` — запросы и состояние; `visibility.ts` — чистые функции видимости: отметить, запомнить и откатить |
| `shared/site` | Статус витрины в шапке кабинета (работает / есть неопубликованные изменения / черновик / снята): чистая функция по `/v1/site` и `/v1/site/versions`; перечитывается по сигналу `siteChanged()` после сохранения, публикации, отката и снятия |
| `shared/hooks` | Горячие клавиши (`?`) и меню команд `⌘K` — общий реестр, экраны регистрируют свои действия; `optimistic` — запрос с разбором ошибок и правка сразу на экране с откатом |
| `features/session` | Вход, продление и напоминания о конце сессии; `model/session.ts` — состояния кабинета (загрузка, вход, кабинет, ошибка) и переходы между ними |
| `features/versions` | Версии витрины: просмотр, откат, снятие с публикации |
| `app` | Запуск, шапка кабинета с вкладками, меню команд |
| `web/storefront/lib` | Контракт опубликованного документа, чтение `/public/v1` (кэш результата 30 с с тегом `site:<slug>`), ссылки от корня витрины, метаданные |
| `web/storefront/blocks` | Единственная реализация 11 блоков: компонент и CSS-модуль рядом, реестр «тип → компонент», страница `Page`; незнакомый тип или версия новее пропускаются |
| `web/storefront/app/s/[slug]` | Главная, страница товара `/p/<nmId>-<название>`, «Купить на WB» `/go/<nmId>` → 302 на WB с UTM, «Витрина недоступна» |

#### Одни блоки для витрины и превью

Блоки рисует один код — `web/storefront/blocks`. Он живёт у витрины (её видит покупатель) и не зависит ни от Next, ни от кабинета: только React и CSS-модули. Кабинет подключает ту же папку ссылкой `web/admin/blocks`, поэтому общего пакета, третьей сборки и версий нет, а правка блока попадает сразу в обе части.

- **Холст.** `Canvas.tsx` рисует `Page` витрины и передаёт ей `frame` — обёртку блока с выделением, кнопками и пометками. Служебное лежит поверх (`data-chrome`) и раскладку не двигает; сами блоки неактивны (`inert`).
- **Ширина.** Раскладка зависит от ширины страницы, а не окна: в блоках `@container` и `cqi` вместо `@media` и `vw`. Холст — 1184 px («компьютер») или 390 px («телефон»); не влезает — уменьшается целиком (`zoom`).
- **Изоляция.** Страница витрины не зависит от глобальных стилей вокруг: в `page.module.css` она сбрасывает чужое (`all: revert`), поэтому сброс и токены `@larek/ui` на блоки не действуют. Служебное конструктора под сброс не попадает. Переменные блоков — с суффиксом `-shop` (`--accent-shop` — цвет магазина), чтобы не пересекаться с токенами кита.
- **React.** У кабинета React 18, у витрины 19. Каждая сборка берёт свой (`resolve.dedupe` в `vite.config.ts`, `paths` в `tsconfig.json`), поэтому в блоках — только то, что есть в обеих версиях.
- **Образ.** Он собирается из папки сервиса, а ссылка ведёт наружу, поэтому CI передаёт контекст через `tar -ch . | docker build -`: ссылки становятся файлами. Обычный `docker build .` в `web/admin` упадёт.
- **Почему не витрина в iframe.** Точность та же, но кабинету понадобились бы запущенная витрина, вход в неё для черновиков, обмен сообщениями между доменами и своя реализация перетаскивания через границу iframe.

Скриншотные тесты `web/visual` рисуют эталоны `testdata/pages` в настоящем кабинете и на настоящей витрине и сравнивают блоки попарно: место, размер, картинку — на ширине телефона и компьютера. Хранимых снимков нет, картинки локальные.

## 2. Контракты модулей

### Внешний контракт — OpenAPI

Источник правды — `api/schema.yaml` (OpenAPI 3.0.3). Из него генерируются сервер (`internal/api/server.gen.go`, oapi-codegen) и типы админки (`web/admin/src/shared/api/schema.d.ts`, openapi-typescript). Ошибки — `application/problem+json` (RFC 9457).

| Операция | Метод и путь | Успех | Ошибки |
|---|---|---|---|
| `createSession` | `POST /v1/session` | 200 `Me` + cookie `__Host-wbsite_session` | 400 не токен WB, 422 истёк / нет категорий / отклонён WB, 502 WB не ответил |
| `deleteSession` | `DELETE /v1/session` | 204, cookie удалена | — |
| `getMe` | `GET /v1/me` | 200 `Me` | 401 |
| `listProducts` | `GET /v1/products?cursor&limit&q` | 200 `ProductList` | 400 неверный курсор, 401 |
| `updateProduct` | `PATCH /v1/products/{id}` | 200 `Product` | 400, 401, 404 чужой, 422 архивный |
| `bulkUpdateProducts` | `POST /v1/products/bulk` | 200 `{changed}` | 400 нужно ids или all, 401 |
| `listSyncRuns` | `GET /v1/sync/runs` | 200 `{items: SyncRun[]}` | 401 |
| `getSite` | `GET /v1/site` | 200 `Site` со страницами | 401 |
| `updateSite` | `PATCH /v1/site` | 200 `Site` | 400 цвет не из готовых, 401 |
| `uploadMedia` | `POST /v1/media` (multipart: `kind`, `file`) | 201 `{file}` | 400, 401, 413 больше 2/5 МБ, 415 не PNG/JPEG/WebP, 503 хранилище не настроено |
| `getMedia` | `GET /v1/media/{file}` | 200 картинка | 401, 404 чужая |
| `getPublicMedia` | `GET /public/v1/sites/{slug}/media/{file}` | 200 картинка, кэш навсегда | 404 черновик, снята, чужая |
| `publishSite` | `POST /v1/site/publish` | 202 `{jobId}` | 401, 422 правила публикации, 503 предыдущая завершается |
| `getJob` | `GET /v1/jobs/{id}` | 200 `Job` | 401, 404 чужая |
| `listSiteVersions` | `GET /v1/site/versions` | 200 `{items: SiteVersion[]}` | 401 |
| `getSiteVersion` | `GET /v1/site/versions/{number}` | 200 версия с манифестом | 401, 404 |
| `restoreSiteVersion` | `POST /v1/site/versions/{number}/restore` | 200 `SiteSummary` | 401, 404 |
| `unpublishSite` | `POST /v1/site/unpublish` | 200 `SiteSummary` | 401, 422 не опубликована |
| `getPublicSite` | `GET /public/v1/sites/{slug}` | 200 манифест, `ETag` | 304, 404 черновик или снята |
| `getPublicProduct` | `GET /public/v1/sites/{slug}/products/{nmId}` | 200 документ товара, `ETag` | 304, 404 |
| `updatePage` | `PUT /v1/site/pages/{id}` | 200 `Page` | 400, 401, 404, 422 `errors` по блокам |

Сессия живёт 24 часа с момента входа (`auth.TTL`), но не дольше токена WB; запросы её не продлевают, дальше API отвечает 401 и кабинет снова просит токен. Конец сессии — `Me.sessionExpiresAt`: за час, 30 и 15 минут кабинет предлагает войти ещё раз поверх открытой страницы (`SessionGuard`), это открывает новую сессию. Сессий у магазина может быть несколько — по одной на браузер. Изменяющие запросы с чужим `Origin` получают 403 (защита от CSRF). Пути `/public/` роутер пропускает мимо сессии и проверки `Origin`: там только `GET` опубликованного, без данных черновика, токена и `workspace_id`.

### Внутренние контракты — интерфейсы Go

Интерфейс объявляет тот модуль, который его использует (consumer-defined interfaces). Поэтому use case можно проверить подставными реализациями, а адаптер заменить без правок сценария.

| Потребитель | Интерфейс | Методы | Реализация |
|---|---|---|---|
| `usecase/session` | `Accounts` | `FindConnection`, `CreateWorkspace`, `SlugTaken`, `MarkConnectionActive`, `Overview`, `CreateSession`, `ResolveSession`, `DeleteSession` | `repository/accounts.Repo` |
| `usecase/session` | `TokenStore` | `Put`, `Info` | `tokens.Store` (vault) |
| `usecase/session` | `Enqueuer` | `Enqueue` | `repository/jobs.Repo` |
| `usecase/session` | `WBClient` + фабрика `NewWB` | `Ping`, `SellerInfo` | `gateway/wb.Client` через `wb.Factory` |
| `usecase/importer` | `Catalog` | `GetRun`, `StartRun`, `UpsertProduct`, `SaveProgress`, `ArchiveMissing`, `FinishRun` | `repository/catalog.Repo` |
| `usecase/importer` | `TokenOpener` | `Open` | `tokens.Store` |
| `usecase/importer` | `CardLister` + фабрика `NewWB` | `ListCards` | `gateway/wb.Client` |
| `usecase/products` | `Overrides` | `SetVisible`, `SetVisibleMany` | `repository/overrides.Repo` |
| `usecase/products` | `Reader` | `Get` | `repository/catalog.Repo` |
| `usecase/publishing` | `Repo` | `Draft`, `InsertVersion`, `Show`, `Versions`, `Version`, `Restore`, `Unpublish`, `Published`, `PublishedProduct` | `repository/publishing.Repo` |
| `usecase/publishing` | `Jobs`, `Tx` | `EnqueueID`; `Do` | `repository/jobs.Repo`; `db.DB` |
| `usecase/sites` | `Repo` | `Get`, `PageKind`, `SaveBlocks`, `MissingNmIDs` | `repository/sites.Repo` |
| `worker` | `Queue` | `Claim`, `Complete`, `Retry`, `Fail` | `repository/jobs.Repo` |
| `worker` | `tasks.Task` | `Kind()` | типизированные задачи (`tasks.ImportCards`) |
| `api/*` | `Sessions`, `Lister`, `Getter`, `RunLister`, `Products`, `Sites`, `Pages` | `Login`, `Me`, `Logout`; `List`, `Get`; `RecentRuns`; `SetVisible`, `SetVisibleMany`; `Site`, `SavePage` | `usecase/session.Service`, `repository/catalog.Repo`, `usecase/products.Service`, `usecase/sites.Service` |
| `auth` | `Resolver` | `Resolve` | `usecase/session.Service` |

### Контракт задачи воркера

Задача — строка в таблице `jobs`: `kind` и `args` (JSON). Типы задач описаны в одном месте, в пакете `internal/tasks`: структура аргументов и её `Kind()`. Постановщик (`session`) и исполнитель (`cmd/worker/jobs`) используют один и тот же тип, поэтому опечатка в имени или в поле JSON ловится компилятором.

| Kind | Аргументы | Кто ставит | Кто выполняет |
|---|---|---|---|
| `import_cards` | `{"connectionId": uuid}` | `session.Login`, уникально по подключению | `importer.ImportCards`; при окончательном провале `Abandon` закрывает прогон |
| `publish_site` | `{"siteId": uuid}` | `publishing.Request`, уникально по витрине | `publishing.Publish` — одна транзакция; при провале витрина остаётся на прежней версии, причина — в статусе задачи |

Таблица «вид задачи → обработчик» и «окончательный провал → что закрыть» — `routes` в `cmd/worker/jobs` (`worker.On`, `worker.OnFail`).

### Публикация

Снапшот собирается из **сохранённого** черновика и видимых активных товаров в одной транзакции (строка витрины заблокирована): `blocks.CatalogDoc` и `blocks.ProductDoc` → манифест версии (`wbsite.site/1`: магазин, тема, главная, список товаров) и документ каждого товара (`site_version_products.doc`) → версия `max + 1` → `sites.published_version_id`. Версии не меняются (триггер), откат переключает `published_version_id`, снятие — `status = 'unpublished'`.

Настройки блоков: ссылки шапки и подвала и кнопка баннера — `{label, action}` с действием `open_url` или `scroll_to` к блоку той же страницы (проверяет `blocks.Validate`); блок «Преимущества» (`features`); контакты подвала — сервер собирает готовые ссылки `tel:`, `wa.me`, `t.me` в `data.contacts`; сетка «похожие» (`source.kind = same_subject`) — товары того же предмета WB, только на странице товара. Цвет магазина — `sites.theme.accent` из готовых (`blocks.Accents`, контраст белого текста ≥ 4,5:1).

Свои картинки (логотип `header.logo`, фон баннера `banner.image`): формат — по сигнатуре (PNG, JPEG, WebP; SVG нельзя), логотип до 2 МБ, баннер до 5 МБ; имя — `<sha256>.<ext>`, ключ хранилища `<S3_PREFIX>/workspaces/<workspace_id>/media/<имя>` строится только из UUID сессии и проверенного имени; строка в `media_assets` с `origin = 'upload'`. Клиент S3 — `internal/gateway/s3` (подпись SigV4 на стандартной библиотеке, без зависимостей). Витрина отдаёт картинку по `/s/<slug>/img/<имя>`, беря её у `wbsite-api` (ключи S3 есть только у API, `workspace_id` наружу не выходит).

Отступление от «архитектуры MVP»: пока нет зеркала фото в S3, в `Image.src` — ссылки CDN WB; зеркалирование — вместе с загрузкой своих картинок. Обновление витрины — кэш результата чтения на 30 секунд (`unstable_cache`, тег `site:<slug>`), без вебхука и нового секрета. Кэш fetch в Next хранит только ответы 200, поэтому снятая витрина (404) через него не исчезала бы; кэшируется результат, включая «витрины нет».

## 3. Архитектурный прототип

Прототип — тонкий срез через все слои: вход по токену → пространство продавца → импорт карточек воркером → список товаров в кабинете. Он сделан в коммитах `f5dd26e` и `afd0581` и покрыт интеграционными тестами на настоящем Postgres (`go test -tags integration ./...`).

```mermaid
sequenceDiagram
  autonumber
  actor S as Продавец
  participant A as wbsite-admin
  participant H as api/create_session
  participant U as usecase/session
  participant W as gateway/wb
  participant DB as Postgres
  participant V as vault
  participant R as worker
  participant I as usecase/importer

  S->>A: вставляет токен WB
  A->>H: POST /v1/session {token}
  H->>U: Login(token)
  U->>U: ParseToken: sid, срок, категории
  U->>W: Ping content, Ping feedbacks, SellerInfo
  W-->>U: OK, название магазина
  rect rgb(240,240,240)
    note over U,DB: одна транзакция
    U->>DB: найти или создать пространство, витрину и страницы
    U->>V: сохранить токен (Put)
    U->>DB: создать сессию
    U->>DB: поставить задачу import_cards (NOTIFY)
  end
  H-->>A: 200 Me + cookie сессии
  A->>H: GET /v1/products, GET /v1/sync/runs (опрос)
  DB-->>R: NOTIFY wbsite_jobs
  R->>DB: Claim (FOR UPDATE SKIP LOCKED)
  R->>I: ImportCards(job)
  I->>V: Open токена
  loop страницы по курсору
    I->>W: ListCards(cursor)
    I->>DB: upsert товаров и фото, сохранить курсор
  end
  I->>DB: архивировать пропавшие, FinishRun
  R->>DB: Complete
  A->>H: GET /v1/sync/runs → done, перезагрузка списка
```

Что прототип подтвердил:

- **Слои и контракты работают сквозь весь сценарий.** HTTP-слой знает только use case, use case знает только интерфейсы, адаптеры подменяются в тестах.
- **Очередь на Postgres.** Задача ставится в той же транзакции, что и данные, поэтому не бывает пространства без импорта или импорта без пространства.
- **Импорт продолжается после сбоя.** Курсор сохраняется после каждой страницы. Правки продавца импорт не трогает, они лежат в отдельных таблицах.
- **Внешний API за адаптером.** Лимиты и повторы WB живут в `gateway/wb` и не протекают в сценарии.

Что дальше по плану: импорт отзывов, модерация в кабинете, зеркалирование фото в S3, публикация снапшота и рендер витрины из блоков.
