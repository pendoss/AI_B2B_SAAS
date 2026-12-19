import { registry } from "../../../../blocks";
import type { Feature } from "../../../../blocks/features";
import { bool, list, num, str } from "../../../../blocks/props";
import type { Block as PageBlock, Link } from "../../../../blocks/types";
import { adminApi } from "../../../shared/api/admin";
import type { Block, BlockType, Product } from "../../../shared/api/client";
import type { Resolved } from "./resolved";

// Превью рисуют блоки самой витрины (web/admin/blocks — ссылка на web/storefront/blocks). Здесь —
// только то, чего у черновика ещё нет: данные до ответа сервера, подписи вместо незаполненных
// полей и пометки продавцу. Вид блоков отсюда не меняется.

export type Device = "desktop" | "mobile";

export type PreviewData = {
  shopName: string;
  sample?: Product; // пример товара для шаблона страницы товара
  resolved?: Resolved; // документ превью от сервера
  device: Device;
  accent?: string; // цвет магазина
};

type Bag = Record<string, unknown>;

/** hidden — почему покупатель не увидит блок; tag — короткая отметка на виду, блок от неё не меняется. */
export type Note = { hidden?: string; tag?: string };

const image = (file: string) => (file ? { src: adminApi.mediaUrl(file), alt: "" } : undefined);

/** Контакты подвала как в contacts (resolve.go): пустые поля не показываются; ссылки на холсте не работают. */
function contacts(p: Bag) {
  const telegram = str(p, "telegram").replace(/^@/, "");
  const labels = { phone: str(p, "phone"), whatsapp: str(p, "whatsapp") && "WhatsApp", telegram: telegram && `@${telegram}` };
  return Object.entries(labels).flatMap(([kind, label]) => (label ? [{ kind, label, href: "" }] : []));
}

// Данные из настроек блока и магазина: известны сразу, ответа сервера ждать не нужно.
const own: Partial<Record<BlockType, (p: Bag, shopName: string) => Bag>> = {
  header: (p, shopName) => ({ shopTitle: shopName, logo: image(str(p, "logo")) }),
  banner: (p) => ({ image: image(str(p, "image")) }),
  footer: (p, shopName) => ({ legal: shopName, contacts: contacts(p) }),
};

// Блоки товара, пока сервер не ответил (или на витрине нет товаров), — на примере товара магазина.
const sampled: Partial<Record<BlockType, (s?: Product) => Bag>> = {
  product_gallery: (s) => ({ media: (s?.photos ?? []).filter((ph) => ph.visible).map((ph) => ({ src: ph.url, alt: "" })) }),
  product_info: (s) => ({
    title: s?.title || "Название товара",
    brand: s ? s.brand : "Бренд",
    vendorCode: s?.vendorCode || "—",
    buy: { type: "open_url", url: "" },
  }),
  product_description: (s) => ({ text: s?.description || "Описание товара с Wildberries или ваше." }),
  product_specs: (s) => ({ items: s ? s.characteristics.map((c) => ({ name: c.name, value: c.values.join(", ") })) : [{ name: "Характеристики товара", value: "с Wildberries" }] }),
};

const labelled = (link: Link, placeholder: string): Link => ({ ...link, label: link.label || placeholder });

/** Подписи вместо незаполненных полей — чтобы было видно, что настраивается. */
const filled: Partial<Record<BlockType, (p: Bag) => Bag>> = {
  header: (p) => ({ links: list<Link>(p, "links").map((l) => labelled(l, "Ссылка")) }),
  footer: (p) => ({ links: list<Link>(p, "links").map((l) => labelled(l, "Ссылка")) }),
  banner: (p) => ({ heading: str(p, "heading") || "Заголовок баннера", cta: p.cta && labelled(p.cta as Link, "Кнопка") }),
  text: (p) => ({ body: str(p, "body") || (str(p, "heading") ? "" : "Текст блока — заполните его справа") }),
  features: (p) => ({ items: list<Feature>(p, "items").map((f) => ({ ...f, title: f.title || "Заголовок карточки" })) }),
};

const reasons: Partial<Record<BlockType, (p: Bag) => string>> = {
  banner: () => "нет заголовка",
  text: () => "нет текста",
  features: () => "нет карточек",
  product_grid: (p) => ((p.source as Bag | undefined)?.kind === "manual" ? "выберите товары справа — из тех, что на витрине" : "нет подходящих товаров на витрине"),
  product_description: () => "у товара нет описания",
  product_specs: () => "у товара нет характеристик",
  reviews: (p) => {
    if (!bool(p, "show", true)) return "показ отзывов выключен в настройках блока";
    const min = num(p, "minRating", 0);
    return `у этого товара нет отзывов${min > 1 ? ` с оценкой от ${min}` : ""} или они выключены в его карточке. Выберите для примера другой товар над холстом.`;
  },
};

function noteFor(block: PageBlock, waiting: boolean, noProducts?: boolean): Note {
  const { type, props, data } = block;
  if (waiting) return noProducts ? { hidden: "на витрине нет товаров — отметьте «На витрине» в разделе «Товары»" } : { tag: "Загружаем данные витрины…" };
  if (registry[type]?.empty?.(block)) return { hidden: reasons[type as BlockType]?.(props) ?? "блок пуст" };
  if (type === "header" && bool(props, "sticky", true)) return { tag: "закреплена" };
  if (type === "product_info" && bool(props, "showRating", true) && !data.rating) return { tag: "рейтинга не будет: у товара нет отзывов" };
  return {};
}

/** Блок черновика таким, каким его нарисует витрина, и пометка продавцу. */
export function previewBlock({ id, type, v, props }: Block, { shopName, sample, resolved }: PreviewData): { block: PageBlock; note: Note } {
  const data = own[type]?.(props, shopName) ?? resolved?.byBlock[id] ?? sampled[type]?.(sample);
  const waiting = !data && (type === "product_grid" || type === "reviews"); // эти данные знает только сервер
  const block = { id, type, v, props, data: data ?? {} };
  return { block: { ...block, props: { ...props, ...filled[type]?.(props) } }, note: noteFor(block, waiting, resolved?.noProducts) };
}
