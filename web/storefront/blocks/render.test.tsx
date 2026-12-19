import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { golden } from "../lib/golden";
import { Page, supported } from ".";

afterEach(cleanup);

const show = (name: string, theme = {}) => render(<Page blocks={golden(name).blocks} theme={theme} base="/s/sever" />);

describe("рендер эталонных документов", () => {
  it("каталог: шапка, баннер, сетки с карточками, подвал; ссылки от адреса витрины", () => {
    const { container } = show("catalog");
    expect(screen.getByRole("link", { name: /Север/ }).getAttribute("href")).toBe("/s/sever");
    expect(screen.getByRole("heading", { name: "Зима" })).toBeTruthy();
    const card = screen.getAllByRole("link", { name: /Куртка зимняя/ })[0];
    expect(card.getAttribute("href")).toBe("/s/sever/p/101-kurtka-zimnyaya");
    expect(screen.getAllByText("Нет фото").length).toBeGreaterThan(0); // товар без фото
    const imgs = container.querySelectorAll(".grid img"); // логотип в шапке — не фото товара
    expect(imgs[0].getAttribute("fetchpriority")).toBe("high"); // первая картинка страницы
    expect([...imgs].slice(1).every((i) => !i.hasAttribute("fetchpriority") && i.getAttribute("loading") === "lazy")).toBe(true);
    expect([...imgs].every((i) => i.getAttribute("alt") === "" && i.getAttribute("width") && i.getAttribute("height"))).toBe(true);
    expect(card.textContent).toBe("Куртка зимняя★ Рейтинг 4,5"); // имя ссылки — название и рейтинг, без повтора из alt
    expect(screen.getAllByRole("link", { name: /Шарф/ })[0].textContent).toBe("Шарф"); // нет отзывов — нет рейтинга
    expect(screen.getByRole("contentinfo").textContent).toContain("покупка и доставка — на Wildberries");
  });

  it("товар: галерея, название, «Купить на Wildberries» через /go с блоком, характеристики, рейтинг, отзывы лентой", () => {
    show("product");
    expect(screen.getByRole("heading", { level: 1, name: "Куртка зимняя" })).toBeTruthy();
    expect(screen.getByRole("link", { name: "Купить на Wildberries" }).getAttribute("href")).toBe("/s/sever/go/101?b=info");
    const gallery = screen.getByRole("list", { name: "Фото товара" });
    expect(within(gallery).getAllByRole("img", { name: "Куртка зимняя" })).toHaveLength(2);
    expect(gallery.tabIndex).toBe(0); // прокрутка фото с клавиатуры
    expect(screen.getByText("Цвет").nextElementSibling?.textContent).toBe("красный, синий");
    expect(screen.getByText("Тёплая куртка на зиму.")).toBeTruthy();
    expect(screen.getByText(/Рейтинг/).textContent).toBe("★ Рейтинг 4,5 · 2 отзыва");
    // Отзывы — ровно те, что собрал сервер (оценка не ниже 4, с именем), лентой.
    const reviews = screen.getByRole("list", { name: "Отзывы покупателей" });
    expect(reviews.className).toContain("carousel");
    const items = within(reviews).getAllByRole("listitem");
    expect(items).toHaveLength(1);
    expect(items[0].textContent).toContain("Тёплая, не продувает.");
    expect(items[0].textContent).toContain("Анна · 1 декабря 2026 г.");
    expect(items[0].textContent).toContain("Ответ продавцаСпасибо!");
  });

  it("галерея: кнопки листают на одно фото, у краёв ленты прячутся; счётчик — видимое фото", () => {
    show("product");
    const gallery = screen.getByRole("list", { name: "Фото товара" });
    const [a, b] = Array.from(gallery.children) as HTMLElement[];
    Object.defineProperty(b, "offsetLeft", { value: 300 });
    Object.defineProperties(gallery, { clientWidth: { value: 300 }, scrollWidth: { value: 600 } });
    gallery.scrollBy = vi.fn();
    const prev = screen.getByRole("button", { name: "Предыдущее фото" }) as HTMLButtonElement;
    const next = screen.getByRole("button", { name: "Следующее фото" }) as HTMLButtonElement;
    fireEvent.scroll(gallery);
    expect([prev.disabled, next.disabled]).toEqual([true, false]);
    fireEvent.click(next);
    expect(gallery.scrollBy).toHaveBeenCalledWith({ left: 300 - a.offsetLeft, behavior: "smooth" });
    gallery.scrollLeft = 300;
    fireEvent.scroll(gallery);
    expect([prev.disabled, next.disabled]).toEqual([false, true]);
    expect(screen.getByText("2 / 2")).toBeTruthy();
  });

  it("увеличение по клику: фото на весь экран, листание кнопками и стрелками, закрытие; zoom=false — без кнопок", () => {
    show("product");
    fireEvent.click(screen.getByRole("button", { name: "Увеличить фото 2 из 2" }));
    const dialog = screen.getByRole("dialog", { name: "Фото товара" });
    const src = () => dialog.querySelector("img")!.getAttribute("src");
    const second = src();
    expect(within(dialog).getByText("2 / 2")).toBeTruthy();
    fireEvent.click(within(dialog).getByRole("button", { name: "Следующее фото" }));
    expect(within(dialog).getByText("1 / 2")).toBeTruthy();
    fireEvent.keyDown(dialog, { key: "ArrowLeft" });
    expect(src()).toBe(second);
    fireEvent.click(within(dialog).getByRole("button", { name: "Закрыть" }));
    expect(screen.queryByRole("dialog")).toBeNull();
    cleanup();

    const doc = golden("product").blocks;
    const off = doc.map((b) => (b.type === "product_gallery" ? { ...b, props: { ...b.props, zoom: false } } : b));
    render(<Page blocks={off} theme={{}} base="/s/sever" />);
    expect(screen.queryByRole("button", { name: /Увеличить фото/ })).toBeNull();
  });

  it("галерея слева (layout=side): название, кнопка и описание — в колонке рядом с фото; по умолчанию — под лентой", () => {
    const doc = golden("product").blocks;
    const side = doc.map((b) => (b.type === "product_gallery" ? { ...b, props: { ...b.props, layout: "side" } } : b));
    const { container } = render(<Page blocks={side} theme={{}} base="/s/sever" />);
    const aside = container.querySelector(".side > :not(.block)")!;
    expect(Array.from(aside.children).map((c) => c.id)).toEqual(doc.filter((b) => ["product_info", "product_description"].includes(b.type)).map((b) => b.id));
    expect(container.querySelector(".side > #gallery")).toBeTruthy();
    cleanup();
    expect(show("product").container.querySelector(".side")).toBeNull();
  });

  it("настройки блоков: ссылки шапки и кнопка баннера к блоку, «Преимущества», контакты в подвале", () => {
    show("catalog");
    const nav = screen.getByRole("navigation", { name: "Разделы магазина" });
    expect(within(nav).getByRole("link", { name: "Товары" }).getAttribute("href")).toBe("#grid");
    expect(screen.getByRole("link", { name: "Смотреть" }).getAttribute("href")).toBe("#grid");
    expect(screen.getByRole("heading", { name: "Почему мы" })).toBeTruthy();
    expect(screen.getByRole("heading", { level: 3, name: "Доставка" })).toBeTruthy();
    const contacts = within(screen.getByRole("list", { name: "Контакты" }));
    expect(contacts.getByRole("link", { name: "+7 (900) 123-45-67" }).getAttribute("href")).toBe("tel:+79001234567");
    const tg = contacts.getByRole("link", { name: "@sever_shop" });
    expect([tg.getAttribute("href"), tg.getAttribute("target")]).toEqual(["https://t.me/sever_shop", "_blank"]);
    expect(document.getElementById("grid")).toBeTruthy(); // цель ссылок «к блоку» есть на странице
  });

  it("свои картинки: логотип в шапке и фон баннера — с адреса витрины", () => {
    const { container } = show("catalog");
    const logo = container.querySelector(".logoImage");
    expect(logo?.getAttribute("src")).toBe(`/s/sever/img/${"a".repeat(64)}.webp`);
    expect(logo?.getAttribute("alt")).toBe(""); // рядом название магазина
    const banner = container.querySelector(".banner.withImage") as HTMLElement;
    expect(banner.style.backgroundImage).toContain(`/s/sever/img/${"a".repeat(64)}.jpg`);
  });

  it("похожие товары на странице товара: тот же предмет, без самого товара", () => {
    show("product");
    const similar = screen.getByRole("region", { name: "Похожие" });
    expect(within(similar).getAllByRole("link").map((a) => a.textContent)).toEqual(["Шарф"]);
  });

  it("пустые данные: без фото, описания и соседей — страница рисуется, пустые блоки скрыты", () => {
    show("empty");
    expect(screen.getByRole("heading", { level: 1, name: "Шапка" })).toBeTruthy();
    expect(screen.getByText("Нет фото")).toBeTruthy();
    expect(screen.queryByRole("heading", { name: "Описание" })).toBeNull();
    expect(screen.queryByRole("heading", { name: "Характеристики" })).toBeNull();
    expect(screen.queryByRole("heading", { name: "Отзывы" })).toBeNull();
    expect(screen.queryByText(/Рейтинг/)).toBeNull();
  });

  it("неизвестный тип и версия новее — пропущены, остальное рисуется", () => {
    const doc = golden("unknown").blocks;
    expect(supported(doc).map((b) => b.id)).toEqual(["hello"]);
    show("unknown");
    expect(screen.getByRole("heading", { name: "Этот блок рисуется" })).toBeTruthy();
    expect(screen.queryByText("Баннер v2")).toBeNull();
  });

  it("текст продавца — как текст, без HTML; цвет из темы", () => {
    const doc = golden("unknown").blocks;
    doc[2].props.body = "<img src=x onerror=alert(1)>";
    const { container } = render(<Page blocks={doc} theme={{ accent: "#0a7" }} base="/s/sever" />);
    expect(container.querySelector("img")).toBeNull();
    expect(screen.getByText("<img src=x onerror=alert(1)>")).toBeTruthy();
    expect((container.querySelector(".page") as HTMLElement).style.getPropertyValue("--accent-shop")).toBe("#0a7");
  });
});
