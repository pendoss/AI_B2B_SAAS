import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { Page } from ".";
import { reviewsCount } from "./info";
import { bool, list, num, str } from "./props";
import type { Block } from "./types";

afterEach(cleanup);

const block = (type: string, props: Record<string, unknown> = {}, data: Record<string, unknown> = {}): Block => ({ id: "b", type, v: 1, props, data });
/** Блок на странице; элемент — его обёртка. */
const draw = (b: Block) => render(<Page blocks={[b]} theme={{}} base="/s/sever" />).container.querySelector("#b")!;

describe("блоки витрины", () => {
  it("чтение props: значение не того вида — по умолчанию", () => {
    const p = { s: "x", n: 2, b: true, l: [1], bad: {} };
    expect([str(p, "s"), str(p, "bad", "d"), num(p, "n", 0), num(p, "s", 5), bool(p, "b", false), bool(p, "n", true)]).toEqual(["x", "d", 2, 5, true, true]);
    expect([list(p, "l"), list(p, "bad")]).toEqual([[1], []]);
  });

  it("пустой баннер и текст не рисуются; текст по центру, абзацы", () => {
    expect(draw(block("banner")).innerHTML).toBe("");
    expect(draw(block("text")).innerHTML).toBe("");
    const el = draw(block("text", { body: "раз\n\nдва", align: "center" }));
    expect(el.querySelectorAll("p")).toHaveLength(2);
    expect(el.querySelector(".center")).toBeTruthy();
  });

  it("подвал: внешние ссылки в новой вкладке с noopener, текст продавца", () => {
    const links = [
      { label: "Доставка", action: { type: "open_url", url: "https://example.com/d", newTab: true } },
      { label: "Каталог", action: { type: "open_page", path: "/" } },
    ];
    draw(block("footer", { links, text: "ИП Иванов" }, { legal: "Север" }));
    const out = screen.getByRole("link", { name: "Доставка" });
    expect([out.getAttribute("target"), out.getAttribute("rel")]).toEqual(["_blank", "noopener noreferrer"]);
    expect(screen.getByRole("link", { name: "Каталог" }).getAttribute("target")).toBeNull();
    expect(screen.getByText("ИП Иванов")).toBeTruthy();
  });

  it("кнопка баннера на внешний сайт — в новой вкладке; без подписи — нет кнопки; «Преимущества» без карточек скрыты", () => {
    draw(block("banner", { heading: "Зима", cta: { label: "Блог", action: { type: "open_url", url: "https://x.ru", newTab: true } } }));
    expect(screen.getByRole("link", { name: "Блог" }).getAttribute("target")).toBe("_blank");
    cleanup();
    draw(block("banner", { heading: "Зима", cta: { label: "", action: { type: "scroll_to", blockId: "grid" } } }));
    expect(screen.queryByRole("link")).toBeNull();
    cleanup();
    expect(draw(block("features", { heading: "Почему мы", items: [] })).innerHTML).toBe("");
  });

  it("о товаре: бренд и артикул по настройкам, без кнопки — если нет действия", () => {
    draw(block("product_info", { showBrand: false, showVendorCode: true }, { title: "Шапка", brand: "Север", vendorCode: "A-1" }));
    expect(screen.getByText("арт. A-1")).toBeTruthy();
    expect(screen.queryByText(/Север/)).toBeNull();
    expect(screen.queryByRole("link")).toBeNull();
  });

  it("описание свёрнуто, лимит характеристик, отзывы с данными видны", () => {
    draw(block("product_description", { collapsed: true }, { text: "длинный текст" }));
    expect(screen.getByText("Читать полностью")).toBeTruthy();
    cleanup();
    const items = [{ name: "a", value: "1" }, { name: "b", value: "2" }];
    const el = draw(block("product_specs", { limit: 1 }, { items }));
    expect(el.querySelectorAll("dt")).toHaveLength(1);
    cleanup();
    draw(block("reviews", {}, { items: [{ text: "Отлично", rating: 5, author: "Анна", date: "2026-12-01" }] }));
    expect(screen.getByText("Отлично")).toBeTruthy();
    expect(screen.getByRole("img", { name: "Оценка 5 из 5" })).toBeTruthy();
    expect(screen.getByText("Анна · 1 декабря 2026 г.")).toBeTruthy();
  });

  it("отзывы: достоинства, недостатки, ответ продавца; лента прокручивается с клавиатуры; пусто — блока нет", () => {
    const r = { rating: 3, text: "Норм", pros: "Тёплая", cons: "Маломерит", answer: "Спасибо!", date: "2026-11-20" };
    draw(block("reviews", { layout: "carousel" }, { items: [r] }));
    expect(screen.getByRole("img", { name: "Оценка 3 из 5" })).toBeTruthy();
    const paras = [...document.querySelectorAll("li p")].map((p) => p.textContent);
    expect(paras).toEqual(["Норм", "Достоинства: Тёплая", "Недостатки: Маломерит", "20 ноября 2026 г.", "Спасибо!"]);
    expect(screen.getByText("Ответ продавца").nextElementSibling?.textContent).toBe("Спасибо!");
    const ribbon = screen.getByRole("list", { name: "Отзывы покупателей" });
    expect([ribbon.className, ribbon.tabIndex]).toEqual(["list carousel", 0]);
    cleanup();
    const el = draw(block("reviews", {}, { items: [] }));
    expect(el.innerHTML).toBe("");
  });

  it("рейтинг в «О товаре»: есть отзывы и showRating — видно; иначе нет", () => {
    const data = { title: "Шапка", rating: { value: 4.5, count: 2 } };
    draw(block("product_info", {}, data));
    expect(screen.getByText(/Рейтинг 4,5/).textContent).toBe("★ Рейтинг 4,5 · 2 отзыва");
    cleanup();
    draw(block("product_info", { showRating: false }, data));
    expect(screen.queryByText(/Рейтинг/)).toBeNull();
    cleanup();
    draw(block("product_info", {}, { title: "Шапка" }));
    expect(screen.queryByText(/Рейтинг/)).toBeNull();
  });

  it("число отзывов склоняется", () => {
    expect([1, 2, 5, 11, 21, 22, 112].map(reviewsCount)).toEqual(["1 отзыв", "2 отзыва", "5 отзывов", "11 отзывов", "21 отзыв", "22 отзыва", "112 отзывов"]);
  });
});
