// Документ страницы wbsite.page/1 — то, что собирает wbsite-api (internal/blocks/resolve.go)
// и рисуют блоки: витрина из /public/v1, превью конструктора — из /v1/site/pages/{id}/preview.

export type Image = { src: string; w?: number; h?: number; alt: string };

/** Действие по нажатию — закрытый список; адреса от корня витрины. */
export type Action =
  | { type: "open_product"; nmId: number; path?: string }
  | { type: "open_page"; path: string }
  | { type: "buy_on_wb"; nmId: number; href: string }
  | { type: "open_url"; url: string; newTab?: boolean }
  | { type: "scroll_to"; blockId: string };

export type Link = { label: string; action: Action };

export type Card = { nmId: number; title: string; image: Image | null; rating?: { value: number; count: number }; action: Action };

export type Block = { id: string; type: string; v: number; props: Record<string, unknown>; data: Record<string, unknown> };

/** Оформление магазина; accent — цвет #rrggbb. */
export type Theme = { accent?: unknown };

/** Откуда рисуется страница: адрес витрины для ссылок и блок, чья первая картинка грузится первой. */
export type Ctx = { base: string; priorityBlock?: string };

// Блок — чистая функция (props, data, ctx) → UI, без запросов внутри.
export type BlockProps = { block: Block; ctx: Ctx };
