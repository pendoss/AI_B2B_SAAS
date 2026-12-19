import type { BlockType, SiteTheme } from "../../../shared/api/client";

// Описание блоков для редактора: подписи, поля панели свойств, значения по умолчанию.
// Контракт полей — internal/blocks/catalog.go (Go проверяет то же при сохранении);
// здесь только то, что нужно интерфейсу. Новый блок = запись здесь + в catalog.go + компонент в web/storefront/blocks.

export type PageKind = "catalog" | "product";

export type Field =
  | { kind: "text"; key: string; label: string; max: number; placeholder?: string; pattern?: [RegExp, string] }
  | { kind: "textarea"; key: string; label: string; max: number; placeholder?: string }
  | { kind: "number"; key: string; label: string; min: number; max: number }
  | { kind: "select"; key: string; label: string; options: [string, string][]; optional?: boolean; numeric?: boolean }
  | { kind: "toggle"; key: string; label: string; hint?: string; on?: true } // on — не задано, значит включено
  | { kind: "source"; key: "source"; label: string }
  | { kind: "links"; key: string; label: string } // до 8 ссылок {label, action}
  | { kind: "link"; key: string; label: string } // одна ссылка-кнопка или ничего
  | { kind: "cards"; key: string; label: string } // 1–4 карточки {title, text}
  | { kind: "image"; key: string; label: string; media: "logo" | "banner"; hint: string }; // своя картинка <sha256>.<ext>

export type BlockSpec = {
  title: string;
  description: string;
  glyph: string; // значок в списке блоков
  pages?: PageKind[]; // нет — на всех страницах
  max?: number;
  requiredOn?: PageKind;
  defaults: (page: PageKind) => Record<string, unknown>;
  fields: Field[];
  note?: string; // что появится позже
};

const columns: Field = { kind: "number", key: "columns", label: "Колонок на компьютере", min: 2, max: 5 };

// Шаблоны контактов подвала — те же, что phoneRe и telegramRe в catalog.go; пустое поле — не показывать.
const phone = (key: string, label: string, hint: string): Field => ({
  kind: "text", key, label, max: 21, placeholder: "+7 900 123-45-67", pattern: [/^\+?[0-9 ()-]{6,20}$/, hint],
});

export const registry: Record<BlockType, BlockSpec> = {
  header: {
    title: "Шапка",
    description: "Название магазина и логотип",
    glyph: "▔",
    max: 1,
    defaults: () => ({ showLogo: true, sticky: true }),
    fields: [
      { kind: "toggle", key: "showLogo", label: "Показывать логотип" },
      { kind: "toggle", key: "sticky", label: "Закреплять при прокрутке" },
      { kind: "image", key: "logo", label: "Логотип", media: "logo", hint: "PNG, JPEG или WebP до 2 МБ, лучше квадратный" },
      { kind: "links", key: "links", label: "Ссылки в шапке" },
    ],
  },
  banner: {
    title: "Баннер",
    description: "Крупный заголовок с подзаголовком",
    glyph: "▣",
    pages: ["catalog"],
    defaults: () => ({ heading: "", subheading: "", height: "m" }),
    fields: [
      { kind: "text", key: "heading", label: "Заголовок", max: 80, placeholder: "Новая коллекция" },
      { kind: "textarea", key: "subheading", label: "Подзаголовок", max: 160 },
      { kind: "select", key: "height", label: "Высота", options: [["s", "Низкий"], ["m", "Средний"], ["l", "Высокий"]] },
      { kind: "image", key: "image", label: "Фон баннера", media: "banner", hint: "PNG, JPEG или WebP до 5 МБ, лучше широкий — от 1600 px" },
      { kind: "link", key: "cta", label: "Кнопка" },
    ],
    note: "Картинку баннера можно будет загрузить, когда появится хранилище фото.",
  },
  text: {
    title: "Текст",
    description: "Заголовок и абзацы: о магазине, доставке, размерах",
    glyph: "¶",
    defaults: () => ({ heading: "", body: "", align: "start" }),
    fields: [
      { kind: "text", key: "heading", label: "Заголовок", max: 80 },
      { kind: "textarea", key: "body", label: "Текст", max: 2000, placeholder: "Пустая строка — новый абзац" },
      { kind: "select", key: "align", label: "Выравнивание", options: [["start", "По левому краю"], ["center", "По центру"]] },
    ],
  },
  features: {
    title: "Преимущества",
    description: "Карточки: доставка, возврат, гарантия",
    glyph: "✓",
    pages: ["catalog", "product"],
    defaults: () => ({
      heading: "Почему мы",
      items: [
        { title: "Доставка WB", text: "Привезём за 1–3 дня" },
        { title: "Возврат", text: "14 дней без вопросов" },
      ],
    }),
    fields: [
      { kind: "text", key: "heading", label: "Заголовок", max: 80 },
      { kind: "cards", key: "items", label: "Карточки" },
    ],
  },
  product_grid: {
    title: "Сетка товаров",
    description: "Товары магазина плиткой",
    glyph: "▦",
    defaults: (page) => ({
      heading: page === "product" ? "Похожие товары" : "",
      source: { kind: "all_visible" },
      sort: "manual",
      columns: 4,
      limit: page === "product" ? 4 : 24,
      showRating: true,
    }),
    fields: [
      { kind: "text", key: "heading", label: "Заголовок", max: 80 },
      { kind: "source", key: "source", label: "Какие товары" },
      { kind: "select", key: "sort", label: "Порядок", options: [["manual", "Как в кабинете"], ["new", "Сначала новые"]] },
      columns,
      { kind: "number", key: "limit", label: "Сколько товаров", min: 1, max: 100 },
      { kind: "toggle", key: "showRating", label: "Показывать рейтинг" },
    ],
  },
  product_gallery: {
    title: "Галерея",
    description: "Фото товара с кнопками листания",
    glyph: "◫",
    pages: ["product"],
    max: 1,
    defaults: () => ({ layout: "top", zoom: true }),
    fields: [
      { kind: "select", key: "layout", label: "Расположение", options: [["top", "Сверху на всю ширину, описание под ней"], ["side", "Слева, название и описание справа"]] },
      { kind: "toggle", key: "zoom", label: "Увеличение по клику" },
    ],
  },
  product_info: {
    title: "О товаре",
    description: "Название, бренд и кнопка «Купить на WB»",
    glyph: "ⓘ",
    pages: ["product"],
    max: 1,
    requiredOn: "product",
    defaults: () => ({ showBrand: true, showVendorCode: false, showRating: true }),
    fields: [
      { kind: "toggle", key: "showBrand", label: "Показывать бренд" },
      { kind: "toggle", key: "showVendorCode", label: "Показывать артикул продавца" },
      { kind: "toggle", key: "showRating", label: "Показывать рейтинг" },
    ],
    note: "Цены нет: кнопка ведёт к актуальной цене на Wildberries.",
  },
  product_description: {
    title: "Описание",
    description: "Описание товара с WB или своё",
    glyph: "≡",
    pages: ["product"],
    max: 1,
    defaults: () => ({ collapsed: false }),
    fields: [{ kind: "toggle", key: "collapsed", label: "Свёрнуто, пока не нажмут «Читать полностью»" }],
  },
  product_specs: {
    title: "Характеристики",
    description: "Таблица характеристик с WB",
    glyph: "☷",
    pages: ["product"],
    max: 1,
    defaults: () => ({ limit: 20 }),
    fields: [{ kind: "number", key: "limit", label: "Сколько характеристик", min: 1, max: 50 }],
  },
  reviews: {
    title: "Отзывы",
    description: "Отзывы покупателей с Wildberries",
    glyph: "★",
    pages: ["product"],
    max: 1,
    defaults: () => ({ show: true, limit: 5, showAuthor: false, layout: "list" }),
    fields: [
      { kind: "toggle", key: "show", label: "Показывать отзывы", on: true, hint: "Сразу на всех товарах. Выключить их у одного товара или скрыть отдельный отзыв можно в карточке товара." },
      { kind: "select", key: "layout", label: "Вид", options: [["list", "Списком"], ["carousel", "Лентой с прокруткой"]] },
      { kind: "number", key: "limit", label: "Сколько отзывов", min: 1, max: 20 },
      {
        kind: "select",
        key: "minRating",
        label: "Оценка не ниже",
        optional: true,
        numeric: true,
        options: [["", "Любая"], ["3", "3 ★"], ["4", "4 ★"], ["5", "5 ★"]],
      },
      { kind: "toggle", key: "showAuthor", label: "Показывать имя автора", hint: "Имя покупателя — персональные данные; по умолчанию скрыто." },
    ],
    note: "Новые отзывы с Wildberries появятся на витрине после следующей публикации.",
  },
  footer: {
    title: "Подвал",
    description: "Текст и ссылки внизу страницы",
    glyph: "▁",
    max: 1,
    defaults: () => ({ text: "", links: [] }),
    fields: [
      { kind: "textarea", key: "text", label: "Текст", max: 300, placeholder: "ИП Иванов И.И., ОГРНИП …" },
      { kind: "links", key: "links", label: "Ссылки" },
      phone("phone", "Телефон", "Телефон: цифры, +, пробелы, скобки и дефисы"),
      phone("whatsapp", "WhatsApp", "Номер WhatsApp: цифры, +, пробелы, скобки и дефисы"),
      {
        kind: "text",
        key: "telegram",
        label: "Telegram",
        max: 33,
        placeholder: "@shop",
        pattern: [/^@?[A-Za-z0-9_]{5,32}$/, "Telegram: имя пользователя, 5–32 латинских буквы, цифры или _"],
      },
    ],
  },
};

export const blockTypes = Object.keys(registry) as BlockType[];

export type Accent = NonNullable<SiteTheme["accent"]>;

/** Цвет магазина по умолчанию; выбрать можно любой #rrggbb (pattern SiteTheme.accent). */
export const defaultAccent: Accent = "#7b2cbf";

export const pageTitles: Record<PageKind, string> = { catalog: "Главная", product: "Страница товара" };
