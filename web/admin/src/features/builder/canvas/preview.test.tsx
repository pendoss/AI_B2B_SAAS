// @vitest-environment jsdom
import { cleanup, render } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { Page } from "../../../../blocks";
import type { Block as PageBlock } from "../../../../blocks/types";
import type { Block, BlockType, Product } from "../../../shared/api/client";
import { productDetail } from "../../../test/fetchMock";
import { previewBlock, type PreviewData } from "./preview";

// Превью рисуют блоки витрины (их вид — в тестах web/storefront и в web/visual). Здесь — что
// кабинет им передаёт: данные до ответа сервера, подписи вместо пустых полей и пометки продавцу.

afterEach(cleanup);

const sample = productDetail() as unknown as Product;
const data = (extra: Partial<PreviewData> = {}): PreviewData => ({ shopName: "Север", sample, device: "desktop", ...extra });

/** Превью одного блока: его обёртка на странице и пометка. */
function show(type: BlockType, props: Record<string, unknown> = {}, extra: Partial<PreviewData> = {}) {
  const { block, note } = previewBlock({ id: "b", type, v: 1, props } as Block, data(extra));
  const el = render(<Page blocks={[block]} theme={{}} base="" />).container.querySelector("#b")!;
  return { el, text: el.textContent, all: (selector: string) => Array.from(el.querySelectorAll(selector)).map((x) => x.textContent), note };
}

/** Ответ сервера с данными блока b. */
const server = (d: Record<string, unknown>) => ({ resolved: { byBlock: { b: d } } });

const link = (label: string) => ({ label, action: { type: "scroll_to", blockId: "grid" } });

// Эталоны лежат вне web/admin: образ кабинета собирается из своей папки, и tsc их не видит.
// Поэтому не import, а import.meta.glob — файлы читает Vitest при запуске из полного репозитория.
type Doc = { page: { title: string }; blocks: PageBlock[] };
const docs = import.meta.glob<Doc>("../../../../../../testdata/pages/*.json", { eager: true, import: "default" });

describe("превью на эталонах testdata/pages — то же, что на витрине", () => {
  it.each(Object.entries(docs).filter(([path]) => !path.endsWith("unknown.json")))("%s", (_, doc) => {
    const byBlock = Object.fromEntries(doc.blocks.map((b) => [b.id, b.data]));
    const drafts = doc.blocks.map(({ data: _, ...b }) => previewBlock(b as Block, data({ sample: undefined, resolved: { byBlock } })).block);
    /** Разметка страницы; адреса у кабинета свои: картинки — у API, ссылки на холсте не работают. */
    const markup = (blocks: PageBlock[]) =>
      render(<Page blocks={blocks} theme={{}} base="" />).container.innerHTML.replace(/ href="[^"]*"/g, "").replace(/[^"(]*\/(img|v1\/media)\//g, "");
    expect(markup(drafts)).toBe(markup(doc.blocks));
  });
});

describe("подписи вместо незаполненных полей", () => {
  it("баннер, текст, карточки, ссылки", () => {
    expect(show("banner").all("h2")).toEqual(["Заголовок баннера"]);
    expect(show("banner", { heading: "Зима", cta: link("") }).all("a")).toEqual(["Кнопка"]);
    expect(show("text").all("p")).toEqual(["Текст блока — заполните его справа"]);
    expect(show("text", { heading: "О нас" }).all("p")).toEqual([]); // заголовка достаточно — на витрине будет он один
    expect(show("features", { items: [{ title: "Доставка", text: "" }, { title: "", text: "" }] }).all("h3")).toEqual(["Доставка", "Заголовок карточки"]);
    expect(show("header", { links: [link("Товары"), link("")] }).all("nav a")).toEqual(["Товары", "Ссылка"]);
    expect(show("footer", { links: [link("")] }).all("nav a")).toEqual(["Ссылка"]);
  });
});

describe("данные, известные без ответа сервера", () => {
  it("шапка и баннер: название магазина, свои картинки с адреса API", () => {
    const f = `${"b".repeat(64)}.png`;
    expect(show("header").text).toBe("ССевер");
    expect(show("header", { logo: f }).el.querySelector("img")?.getAttribute("src")).toContain(`/v1/media/${f}`);
    expect(show("banner", { heading: "Зима", image: f }).el.querySelector("section")?.style.backgroundImage).toContain(`/v1/media/${f}`);
  });

  it("подвал: контакты, пустые не показываются", () => {
    expect(show("footer", { phone: "+7 900 123-45-67", whatsapp: "+79001234567", telegram: "sever_shop" }).all("li")).toEqual(["+7 900 123-45-67", "WhatsApp", "@sever_shop"]);
    expect(show("footer", { phone: "", telegram: "@shop_x" }).all("li")).toEqual(["@shop_x"]);
  });

  it("блоки товара — на примере товара магазина, без него — подписи", () => {
    expect(show("product_info").all("h1")).toEqual(["Куртка зимняя"]);
    expect(show("product_info", { showVendorCode: true }, { sample: undefined }).text).toBe("Название товараБренд · арт. —Купить на Wildberries");
    expect(show("product_description").all("p")).toEqual(["Тёплая куртка"]);
    expect(show("product_specs").all("dd")).toEqual(["красный, синий"]);
    expect(Array.from(show("product_gallery").el.querySelectorAll("img")).map((i) => i.getAttribute("src"))).toEqual(["https://cdn/1.webp"]); // только видимые
    expect(show("product_info", {}, server({ title: "Шарф" })).all("h1")).toEqual(["Шарф"]); // ответ сервера важнее
  });
});

describe("пометки продавцу", () => {
  it("закреплённая шапка; у товара нет рейтинга", () => {
    expect([show("header").note, show("header", { sticky: false }).note]).toEqual([{ tag: "закреплена" }, {}]);
    expect(show("product_info").note.tag).toContain("рейтинга не будет");
    expect(show("product_info", { showRating: false }).note).toEqual({});
    expect(show("product_info", {}, server({ title: "Шапка", rating: { value: 5, count: 1 } })).note).toEqual({});
  });

  it("почему блока не будет на витрине", () => {
    const hidden = (type: BlockType, props = {}, extra = {}) => show(type, props, extra).note.hidden;
    const none = server({ items: [] });
    expect([hidden("banner"), hidden("text"), hidden("features")]).toEqual(["нет заголовка", "нет текста", "нет карточек"]);
    expect(hidden("product_grid", {}, none)).toBe("нет подходящих товаров на витрине");
    expect(hidden("product_grid", { source: { kind: "manual", nmIds: [] } }, none)).toContain("выберите товары справа");
    expect(hidden("reviews", { minRating: 4 }, none)).toContain("у этого товара нет отзывов с оценкой от 4");
    expect(hidden("reviews", { show: false }, none)).toContain("показ отзывов выключен в настройках блока");
    expect(hidden("product_description", {}, server({ text: "" }))).toBe("у товара нет описания");
    expect(hidden("product_specs", {}, none)).toBe("у товара нет характеристик");
  });

  it("сетка и отзывы ждут сервер; нет товаров на витрине — так и сказано", () => {
    expect(show("reviews").note).toEqual({ tag: "Загружаем данные витрины…" });
    expect(show("product_grid", {}, { resolved: { byBlock: {}, noProducts: true } }).note.hidden).toContain("на витрине нет товаров");
  });
});
