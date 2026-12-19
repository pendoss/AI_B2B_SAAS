// @vitest-environment jsdom
import { calls, catalogPageId, me, mockApi, product, productDetail, productPageId, site, siteVersion, type MockResponse, type Route } from "../../test/fetchMock";
import { choose, openMenu, optionsOf } from "../../test/kit";
import { act, cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { Me } from "../../shared/api/client";
import { Builder } from "./Builder";

beforeEach(() => window.history.replaceState(null, "", "/builder"));
afterEach(cleanup);

const savePath = `/v1/site/pages/${catalogPageId}`;
const canvas = () => screen.getByRole("region", { name: /Холст/ });
const palette = () => screen.getByRole("complementary", { name: "Блоки" });

function api(extra: Record<string, Route | { status: number; body?: unknown }> = {}) {
  const d = productDetail();
  mockApi({
    "GET /v1/site": { status: 200, body: site() },
    "GET /v1/products": { status: 200, body: { items: [product(101, { id: d.id, photosCount: 2 }), product(102)], total: 2 } },
    [`GET /v1/products/${d.id}`]: { status: 200, body: d },
    ...extra,
  });
}

async function open() {
  render(<Builder me={me as Me} onSignedOut={() => undefined} />);
  await screen.findByRole("region", { name: "Холст: Главная" });
}

/** Как Postgres jsonb: те же данные, но ключи объектов в другом порядке. */
function reverseKeys(value: unknown): unknown {
  if (Array.isArray(value)) return value.map(reverseKeys);
  if (value === null || typeof value !== "object") return value;
  return Object.fromEntries(Object.entries(value).reverse().map(([k, v]) => [k, reverseKeys(v)]));
}

/** Подписи блоков на холсте в порядке страницы. */
function order() {
  return Array.from(canvas().querySelectorAll("[aria-pressed][id^=label-]")).map((el) => el.textContent?.replace(/^\S+\s/, "").replace(" · ошибка", ""));
}

describe("Builder", () => {
  it("загружает главную: блоки на холсте, в списке — только блоки для этой страницы", async () => {
    api();
    await open();
    expect(order()).toEqual(["Шапка", "Сетка товаров", "Подвал"]);
    expect(within(palette()).queryByText("Галерея")).toBeNull();
    expect(within(palette()).getByText("Баннер")).toBeTruthy();
    expect(screen.getByText("Все изменения сохранены")).toBeTruthy();
    expect((screen.getByText("Сохранить") as HTMLButtonElement).disabled).toBe(true);
    // шапка уже есть — второй не добавить
    expect((within(palette()).getByText("Шапка").closest("button") as HTMLButtonElement).disabled).toBe(true);
    expect(within(canvas()).getByText("Север")).toBeTruthy(); // превью на данных магазина
  });

  it("страница товара: пример — любой товар с витрины, превью сразу на нём", async () => {
    const first = productDetail();
    const second = product(102, { visible: true });
    const asked: unknown[] = [];
    api({
      "GET /v1/products": { status: 200, body: { items: [product(101, { id: first.id, visible: true }), second, product(103, { title: "Не на витрине" })], total: 3 } },
      [`GET /v1/products/${second.id}`]: { status: 200, body: productDetail({ id: second.id, nmId: 102, title: "Товар 102" }) },
      [`POST /v1/site/pages/${productPageId}/preview`]: ({ body }) => {
        asked.push((body as { nmId: number }).nmId);
        return { status: 200, body: { schema: "wbsite.page/1", page: {}, blocks: [] } };
      },
    });
    await open();
    fireEvent.click(screen.getByText("Страница товара"));
    await vi.waitFor(() => expect(asked).toEqual([101]));
    fireEvent.click(screen.getByRole("button", { name: "Товар для примера" }));
    expect(screen.queryByRole("option", { name: "Не на витрине" })).toBeNull();
    fireEvent.click(await screen.findByRole("option", { name: "Товар 102" }));
    await vi.waitFor(() => expect(asked).toEqual([101, 102]));
    expect(screen.getByRole("button", { name: "Товар для примера" }).textContent).toBe("Товар 102");
  });

  it("добавить баннер, заполнить заголовок и сохранить", async () => {
    let body: unknown;
    api({ [`PUT ${savePath}`]: (req) => ((body = req.body), { status: 200, body: { ...site().pages[0], blocks: (req.body as { blocks: unknown[] }).blocks } }) });
    await open();
    fireEvent.click(within(palette()).getByText("Баннер"));
    expect(order()).toEqual(["Шапка", "Сетка товаров", "Баннер", "Подвал"]); // перед подвалом
    fireEvent.change(screen.getByLabelText("Заголовок"), { target: { value: "Осенняя коллекция" } });
    expect(within(canvas()).getByText("Осенняя коллекция")).toBeTruthy();
    expect(screen.getByText("Есть несохранённые изменения")).toBeTruthy();

    await act(async () => fireEvent.click(screen.getByText("Сохранить")));
    expect(await screen.findByText("Сохранено")).toBeTruthy();
    const blocks = (body as { blocks: { id: string; type: string; props: Record<string, unknown> }[] }).blocks;
    expect(blocks.map((b) => b.id)).toEqual(["header", "grid", "banner", "footer"]);
    expect(blocks[2].props).toEqual({ heading: "Осенняя коллекция", subheading: "", height: "m" });
    expect((screen.getByText("Сохранить") as HTMLButtonElement).disabled).toBe(true);
  });

  it("сервер вернул блоки с другим порядком ключей (jsonb) — после сохранения правок нет, и в JSON тоже", async () => {
    api({ [`PUT ${savePath}`]: (req) => ({ status: 200, body: { ...site().pages[0], blocks: reverseKeys((req.body as { blocks: unknown[] }).blocks) } }) });
    await open();
    fireEvent.click(within(palette()).getByText("Баннер"));
    await act(async () => fireEvent.click(screen.getByText("Сохранить")));
    expect(await screen.findByText("Сохранено")).toBeTruthy();
    expect((screen.getByText("Сохранить") as HTMLButtonElement).disabled).toBe(true);
    expect(screen.queryByLabelText(", не сохранено")).toBeNull();

    fireEvent.click(screen.getByRole("radio", { name: "JSON" }));
    const json = screen.getByRole("region", { name: "JSON: Главная" });
    expect(within(json).getByText("Черновик совпадает с сохранённым.")).toBeTruthy();
  });

  it("422 — ошибка у поля и отметка на холсте; правка поля убирает ошибку", async () => {
    api({
      [`PUT ${savePath}`]: {
        status: 422,
        body: { title: "Страница не сохранена: исправьте ошибки в блоках", status: 422, errors: [{ blockId: "text", field: "body", message: "Не длиннее 2000 символов" }] },
      },
    });
    await open();
    fireEvent.click(within(palette()).getByText("Текст"));
    fireEvent.change(screen.getByLabelText("Текст"), { target: { value: "Привет" } });
    await act(async () => fireEvent.click(screen.getByText("Сохранить")));
    expect(await screen.findByText("Не длиннее 2000 символов")).toBeTruthy();
    expect(screen.getByText("Страница не сохранена: исправьте ошибки в блоках")).toBeTruthy();
    expect(canvas().querySelector(".block.hasErrors")).toBeTruthy();
    fireEvent.change(screen.getByLabelText("Текст"), { target: { value: "Короче" } });
    expect(screen.queryByText("Не длиннее 2000 символов")).toBeNull();
  });

  it("«+» между блоками вставляет блок на это место", async () => {
    api();
    await open();
    openMenu(screen.getByLabelText("Вставить блок на место 2"));
    fireEvent.click(within(screen.getByRole("menu")).getByText("Текст"));
    expect(order()).toEqual(["Шапка", "Текст", "Сетка товаров", "Подвал"]);
  });

  it("↑ ↓ и удаление выбранного блока; «Отменить изменения» возвращает сохранённое", async () => {
    api();
    await open();
    fireEvent.click(within(canvas()).getByText(/Сетка товаров/));
    fireEvent.click(screen.getByLabelText("Выше"));
    expect(order()).toEqual(["Сетка товаров", "Шапка", "Подвал"]);
    fireEvent.click(screen.getByLabelText("Ниже"));
    fireEvent.click(screen.getByLabelText("Ниже"));
    expect(order()).toEqual(["Шапка", "Подвал", "Сетка товаров"]);
    fireEvent.click(screen.getByLabelText("Удалить блок"));
    expect(order()).toEqual(["Шапка", "Подвал"]);
    fireEvent.click(screen.getByText("Отменить изменения"));
    expect(order()).toEqual(["Шапка", "Сетка товаров", "Подвал"]);
    expect(screen.getByText("Все изменения сохранены")).toBeTruthy();
  });

  it("с клавиатуры: перестановка и удаление объявляются, фокус не теряется", async () => {
    api();
    await open();
    const live = () => Array.from(document.querySelectorAll("[aria-live=polite]"), (x) => x.textContent?.replace("Отменить", "")).join("");
    const label = (title: string) => within(canvas()).getByRole("button", { name: new RegExp(title) });
    const frame = () => act(() => new Promise((r) => requestAnimationFrame(r)));
    fireEvent.click(label("Сетка товаров"));
    screen.getByLabelText("Выше").focus();
    fireEvent.click(screen.getByLabelText("Выше"));
    expect(live()).toBe("«Сетка товаров»: место 1 из 3");
    await frame();
    expect(document.activeElement).toBe(label("Сетка товаров")); // «Выше» у края недоступна — фокус на блоке
    fireEvent.click(within(palette()).getByText("Баннер"));
    expect(live()).toBe("«Баннер» добавлен: место 2 из 4");
    fireEvent.click(screen.getByLabelText("Удалить блок"));
    await vi.waitFor(() => expect(live()).toBe("«Баннер» удалён"));
    await frame();
    expect(document.activeElement).toBe(label("Шапка")); // соседний блок
    fireEvent.click(label("Шапка"));
    fireEvent.click(screen.getByLabelText("Показывать логотип"));
    expect(live()).toBe("«Баннер» удалён"); // правка поля не объявляется заново
  });

  it("горячие клавиши: Alt+↑, Delete с уведомлением «Отменить», Ctrl+Z, Esc, Ctrl+S; при вводе текста Delete не удаляет блок", async () => {
    let saved = 0;
    api({ [`PUT ${savePath}`]: (req) => (saved++, { status: 200, body: { ...site().pages[0], blocks: (req.body as { blocks: unknown[] }).blocks } }) });
    await open();
    const key = (code: string, mods: object = {}) => fireEvent.keyDown(window, { code, ...mods });
    fireEvent.click(within(canvas()).getByRole("button", { name: /Сетка товаров/ }));
    key("ArrowUp", { altKey: true });
    expect(order()).toEqual(["Сетка товаров", "Шапка", "Подвал"]);
    key("ArrowUp", { altKey: true }); // уже первый — ничего
    expect(order()).toEqual(["Сетка товаров", "Шапка", "Подвал"]);
    key("Delete");
    expect(order()).toEqual(["Шапка", "Подвал"]);
    expect(await screen.findAllByText("«Сетка товаров» удалён")).toHaveLength(1); // уведомление; оно же — объявление читалке
    fireEvent.click(screen.getByRole("button", { name: "Отменить" }));
    expect(order()).toEqual(["Сетка товаров", "Шапка", "Подвал"]);
    key("KeyZ", { ctrlKey: true });
    expect(order()).toEqual(["Шапка", "Сетка товаров", "Подвал"]); // и перестановка отменяется

    fireEvent.click(within(palette()).getByText("Баннер"));
    fireEvent.keyDown(screen.getByLabelText("Заголовок"), { code: "Backspace" });
    expect(order()).toContain("Баннер"); // в поле — это стирание текста
    key("Escape");
    expect(screen.queryByLabelText("Заголовок")).toBeNull();
    expect(screen.getByRole("button", { name: "Сохранить" }).getAttribute("aria-keyshortcuts")).toBe("Control+S Meta+S");
    await act(async () => void key("KeyS", { ctrlKey: true }));
    expect(await screen.findByText("Сохранено")).toBeTruthy();
    expect(saved).toBe(1);
  });

  it("перетаскивание блока из списка на разделитель", async () => {
    api();
    await open();
    const item = within(palette()).getByText("Текст").closest("button")!;
    const slots = canvas().querySelectorAll(".slot");
    fireEvent.dragStart(item, { dataTransfer: { setData: () => undefined } });
    fireEvent.dragOver(slots[0], { dataTransfer: {} });
    fireEvent.drop(slots[0], { dataTransfer: {} });
    expect(order()).toEqual(["Текст", "Шапка", "Сетка товаров", "Подвал"]);
  });

  it("страница товара: свои блоки, «О товаре» удалить нельзя, правки главной не теряются", async () => {
    api();
    await open();
    fireEvent.click(within(palette()).getByText("Текст"));
    fireEvent.click(screen.getByText("Страница товара"));
    expect(window.location.pathname).toBe("/builder/product");
    await screen.findByRole("region", { name: "Холст: Страница товара" });
    expect(order()).toEqual(["Шапка", "Галерея", "О товаре", "Подвал"]);
    expect(within(palette()).queryByText("Баннер")).toBeNull();
    fireEvent.click(within(canvas()).getByText(/О товаре/));
    expect((screen.getByLabelText("Удалить блок") as HTMLButtonElement).disabled).toBe(true);
    expect(screen.getByText(/Обязательный блок страницы товара/)).toBeTruthy();

    fireEvent.click(screen.getByText("Главная"));
    await screen.findByRole("region", { name: "Холст: Главная" });
    expect(order()).toContain("Текст");
    expect(calls.filter((c) => c.path === "/v1/site")).toHaveLength(1);
  });

  it("401 при сохранении — выход из кабинета", async () => {
    api({ [`PUT ${savePath}`]: { status: 401, body: { title: "unauthorized", status: 401 } } });
    let out = 0;
    render(<Builder me={me as Me} onSignedOut={() => out++} />);
    await screen.findByRole("region", { name: "Холст: Главная" });
    fireEvent.click(within(palette()).getByText("Текст"));
    await act(async () => fireEvent.click(screen.getByText("Сохранить")));
    expect(out).toBe(1);
  });

  it("предупреждение при уходе со страницы — только пока есть несохранённые правки", async () => {
    api();
    await open();
    const leave = () => {
      const e = new Event("beforeunload", { cancelable: true });
      window.dispatchEvent(e);
      return e.defaultPrevented;
    };
    expect(leave()).toBe(false);
    fireEvent.click(within(palette()).getByText("Текст"));
    expect(leave()).toBe(true);
    fireEvent.click(screen.getByText("Отменить изменения"));
    expect(leave()).toBe(false);
  });

  it("уход в «Товары» и возврат — та же страница конструктора и те же правки", async () => {
    api();
    await open();
    fireEvent.click(screen.getByText("Страница товара"));
    await screen.findByRole("region", { name: "Холст: Страница товара" });
    fireEvent.click(within(palette()).getByText("Текст"));
    const before = order();
    const nav = (path: string) =>
      act(() => {
        window.history.pushState(null, "", path);
        window.dispatchEvent(new PopStateEvent("popstate"));
      });
    nav("/");
    expect(screen.getByRole("region", { name: "Холст: Страница товара" })).toBeTruthy();
    expect(order()).toEqual(before);
    nav("/builder/product");
    expect(screen.getByRole("region", { name: "Холст: Страница товара" })).toBeTruthy();
    expect(order()).toEqual(before);
    expect(order()).toContain("Текст");
  });

  it("сбой загрузки — ошибка и повтор", async () => {
    let up = false;
    api({ "GET /v1/site": () => (up ? { status: 200, body: site() } : { status: 500, body: { title: "x", status: 500 } }) });
    render(<Builder me={me as Me} onSignedOut={() => undefined} />);
    expect(await screen.findByText("Не удалось загрузить страницы витрины.")).toBeTruthy();
    up = true;
    fireEvent.click(screen.getByText("Попробовать ещё раз"));
    expect(await screen.findByRole("region", { name: "Холст: Главная" })).toBeTruthy();
  });
  it("вид JSON: показывает то же тело, что уходит при сохранении, и возвращается на холст", async () => {
    let sent: unknown;
    api({ [`PUT ${savePath}`]: (req) => ((sent = req.body), { status: 200, body: { ...site().pages[0], blocks: (req.body as { blocks: unknown[] }).blocks } }) });
    await open();
    fireEvent.click(within(palette()).getByText("Баннер"));
    fireEvent.change(screen.getByLabelText("Заголовок"), { target: { value: "Осень" } });

    fireEvent.click(screen.getByRole("radio", { name: "JSON" }));
    const json = screen.getByRole("region", { name: "JSON: Главная" });
    expect(screen.queryByRole("region", { name: /Холст/ })).toBeNull();
    expect(within(json).getByText(`PUT ${savePath}`)).toBeTruthy();
    expect(within(json).getByText(/новых: 1/)).toBeTruthy();
    const shown = JSON.parse(within(json).getByLabelText("Тело запроса сохранения").querySelector("pre")?.textContent ?? "");

    await act(async () => fireEvent.click(screen.getByText("Сохранить")));
    expect(await screen.findByText("Сохранено")).toBeTruthy();
    expect(shown).toEqual(sent);
    expect(within(json).getByText("Черновик совпадает с сохранённым.")).toBeTruthy();

    fireEvent.click(screen.getByRole("radio", { name: "Компьютер" }));
    expect(canvas()).toBeTruthy();
    expect(screen.queryByRole("region", { name: /JSON/ })).toBeNull();
  });

  it("вид JSON: правка в панели свойств сразу меняет документ, клик по блоку в таблице открывает его свойства", async () => {
    api();
    await open();
    fireEvent.click(screen.getByRole("radio", { name: "JSON" }));
    const json = screen.getByRole("region", { name: "JSON: Главная" });
    fireEvent.click(within(json).getByRole("button", { name: "Подвал" }));
    fireEvent.change(screen.getByLabelText("Текст"), { target: { value: "ИП Иванов" } });
    const doc = JSON.parse(within(json).getByLabelText("Тело запроса сохранения").querySelector("pre")?.textContent ?? "") as { blocks: { id: string; props: { text?: string } }[] };
    expect(doc.blocks.find((b) => b.id === "footer")?.props.text).toBe("ИП Иванов");
    expect(within(json).getByText(/изменённых: 1/)).toBeTruthy();
  });
});

describe("Builder: настройки блоков и цвет магазина", () => {
  const canvasAccent = () => (canvas().querySelector(".page") as HTMLElement).style.getPropertyValue("--accent-shop");
  const picker = () => screen.getByLabelText("Выбрать цвет") as HTMLInputElement;
  /** Ведут пикер по цветам и ждут паузу перед сохранением. */
  const pick = (...values: string[]) =>
    act(async () => {
      for (const value of values) fireEvent.change(picker(), { target: { value } });
      await new Promise((r) => setTimeout(r, 350));
    });

  it("ссылка в шапке ведёт к блоку страницы; «Преимущества» — на холсте и среди целей", async () => {
    let body: { blocks: { id: string; props: Record<string, unknown> }[] } | undefined;
    api({ [`PUT ${savePath}`]: (req) => ((body = req.body as typeof body), { status: 200, body: { ...site().pages[0], blocks: body!.blocks } }) });
    await open();
    fireEvent.click(within(palette()).getByText("Преимущества"));
    expect(order()).toEqual(["Шапка", "Сетка товаров", "Преимущества", "Подвал"]);
    expect(within(canvas()).getByText("Доставка WB")).toBeTruthy();

    fireEvent.click(within(canvas()).getByText(/Шапка/));
    fireEvent.click(screen.getByText("Добавить ссылку"));
    fireEvent.change(screen.getByLabelText("Подпись ссылки 1"), { target: { value: "Почему мы" } });
    expect(optionsOf("Цель ссылки 1")).toEqual(["Ссылка на сайт", "К блоку: Сетка товаров", "К блоку: Преимущества", "К блоку: Подвал"]);
    expect(screen.getByLabelText("Подпись ссылки 1")).toBeTruthy(); // Esc закрыл список, а не панель блока
    choose("Цель ссылки 1", "К блоку: Преимущества");
    expect(within(canvas()).getAllByText("Почему мы").length).toBe(2); // пункт меню шапки и заголовок блока
    await act(async () => fireEvent.click(screen.getByText("Сохранить")));
    expect(body!.blocks[0].props.links).toEqual([{ label: "Почему мы", action: { type: "scroll_to", blockId: "features" } }]);
  });

  it("«Похожие» в сетке — только на странице товара", async () => {
    api();
    await open();
    fireEvent.click(within(canvas()).getByText(/Сетка товаров/));
    expect(screen.queryByLabelText("Похожие (тот же предмет на WB)")).toBeNull();
    fireEvent.click(screen.getByText("Страница товара"));
    await screen.findByRole("region", { name: "Холст: Страница товара" });
    fireEvent.click(within(palette()).getByText("Сетка товаров"));
    // Холст показывает товары, которые выбрал сервер для этих (несохранённых) настроек.
    mockApi({
      [`POST /v1/site/pages/${site().pages[1].id}/preview`]: ({ body }) => {
        const blocks = (body as { blocks: { id: string; type: string; props: { source?: { kind: string } } }[] }).blocks;
        const items = (g: (typeof blocks)[number]) => (g.props.source?.kind === "same_subject" ? [{ nmId: 7, title: "Шарф", image: null, action: { type: "open_product", nmId: 7 } }] : []);
        return { status: 200, body: { schema: "wbsite.page/1", page: { title: "Куртка зимняя" }, blocks: blocks.map((b) => ({ ...b, data: { items: items(b) } })) } };
      },
    });
    fireEvent.click(screen.getByLabelText("Похожие (тот же предмет на WB)"));
    expect(await within(canvas()).findByText("Шарф")).toBeTruthy();
    const sent = calls.filter((c) => c.path.endsWith("/preview")).pop()?.body as { blocks: { type: string; props: { source?: unknown } }[] };
    expect(sent.blocks.find((b) => b.type === "product_grid")?.props.source).toEqual({ kind: "same_subject" });
  });

  it("цвет магазина: любой, на холсте и сохраняется без «Сохранить» одним запросом; из ответа сайта — в пикере", async () => {
    api({
      "GET /v1/site": { status: 200, body: { ...site(), theme: { accent: "#047857" } } },
      "PATCH /v1/site": (req) => ({ status: 200, body: { ...site(), theme: (req.body as { theme: unknown }).theme } }),
    });
    await open();
    expect(screen.getByRole("group", { name: "Цвет магазина" })).toBeTruthy();
    expect(picker().value).toBe("#047857");
    expect(canvasAccent()).toBe("#047857");
    await pick("#ff0000", "#ff8800", "#12ab34");
    expect(picker().value).toBe("#12ab34");
    expect(canvasAccent()).toBe("#12ab34");
    expect(calls.filter((c) => c.method === "PATCH").map((c) => c.body)).toEqual([{ theme: { accent: "#12ab34" } }]);
    expect(screen.getByText("Все изменения сохранены")).toBeTruthy();
    expect(screen.getByText("Появится на витрине после публикации")).toBeTruthy();
  });

  it("цвет магазина: выбрали блок раньше паузы — цвет всё равно сохраняется", async () => {
    api({ "PATCH /v1/site": (req) => ({ status: 200, body: { ...site(), theme: (req.body as { theme: unknown }).theme } }) });
    await open();
    fireEvent.change(picker(), { target: { value: "#00aaff" } });
    await act(async () => fireEvent.click(within(canvas()).getByText(/Шапка/)));
    expect(calls.filter((c) => c.method === "PATCH").map((c) => c.body)).toEqual([{ theme: { accent: "#00aaff" } }]);
    expect(canvasAccent()).toBe("#00aaff");
  });

  it("цвет магазина: ошибка — прежний цвет и текст; 401 — выход", async () => {
    api({ "PATCH /v1/site": { status: 400, body: { title: "Недопустимый цвет", status: 400 } } });
    await open();
    expect(picker().value).toBe("#7b2cbf");
    await pick("#b91c1c");
    expect(await screen.findByRole("alert")).toHaveProperty("textContent", "Недопустимый цвет");
    expect(picker().value).toBe("#7b2cbf");
    expect(canvasAccent()).toBe("#7b2cbf");
    const group = screen.getByRole("group", { name: "Цвет магазина" });
    expect(group.getAttribute("aria-describedby")?.split(" ")).toHaveLength(2);
    cleanup();

    api({ "PATCH /v1/site": { status: 401, body: { title: "unauthorized", status: 401 } } });
    let out = 0;
    render(<Builder me={me as Me} onSignedOut={() => out++} />);
    await screen.findByRole("region", { name: "Холст: Главная" });
    await pick("#1f2937");
    expect(out).toBe(1);
    expect(picker().value).toBe("#7b2cbf");
  });
});

describe("Builder: публикация", () => {
  beforeEach(() => vi.useFakeTimers({ shouldAdvanceTime: true }));
  afterEach(() => vi.useRealTimers());

  const jobId = "0192f3c4-0000-7000-8000-0000000000j1";
  const url = "https://sever.wbsite.larek.tech";
  const publishButton = () => screen.getByRole("button", { name: "Опубликовать" }) as HTMLButtonElement;
  const jobCalls = () => calls.filter((c) => c.path === `/v1/jobs/${jobId}`);
  const job = (status: string, extra: Record<string, unknown> = {}) => ({ status: 200, body: { id: jobId, kind: "publish_site", status, createdAt: "2026-12-18T10:00:00Z", ...extra } });
  const unauthorized = { status: 401, body: { title: "unauthorized", status: 401 } };

  /** Публикация с ответами задачи по очереди; последний повторяется. */
  function publishApi(jobs: MockResponse[], extra: Record<string, Route | MockResponse> = {}) {
    api({
      "POST /v1/site/publish": { status: 202, body: { jobId } },
      [`GET /v1/jobs/${jobId}`]: () => (jobs.length > 1 ? jobs.shift()! : jobs[0]),
      "GET /v1/site/versions": { status: 200, body: { items: [siteVersion(3, { current: true, productsCount: 12 }), siteVersion(2)] } },
      ...extra,
    });
  }

  const tick = () => act(() => vi.advanceTimersByTimeAsync(1000));

  it("публикует: «Публикуем…» и кнопка выключена, опрос задачи до done, итог со ссылкой на витрину", async () => {
    publishApi([job("queued"), job("running"), job("done")], { "GET /v1/site": () => ({ status: 200, body: { ...site(), status: "published", url } }) });
    await open();
    await act(async () => fireEvent.click(publishButton()));
    expect(screen.getByText("Публикуем…")).toBeTruthy();
    expect(publishButton().disabled).toBe(true);
    await tick();
    await tick();
    expect(jobCalls()).toHaveLength(2);
    expect(screen.getByText("Публикуем…")).toBeTruthy();
    await tick();
    expect(await screen.findByText(/Опубликовано товаров: 12/)).toBeTruthy();
    expect(screen.getByText(/Опубликованы страницы, сохранённые: Главная — .*; Страница товара — /)).toBeTruthy();
    expect(screen.getByRole("link", { name: "Открыть витрину ↗" }).getAttribute("href")).toBe(url);
    expect(publishButton().disabled).toBe(false);
    await tick();
    expect(jobCalls()).toHaveLength(3); // после done опрос прекращается
    expect(calls.filter((c) => c.method === "POST" && !c.path.endsWith("/preview")).map((c) => c.path)).toEqual(["/v1/site/publish"]);
  });

  it("версии не загрузились и адреса нет — просто «Опубликовано» без ссылки", async () => {
    publishApi([job("done")], { "GET /v1/site/versions": { status: 500, body: { title: "x", status: 500 } } });
    await open();
    await act(async () => fireEvent.click(publishButton()));
    await tick();
    expect(await screen.findByText("Опубликовано")).toBeTruthy();
    expect(screen.queryByRole("link", { name: "Открыть витрину ↗" })).toBeNull();
  });

  it("несохранённые правки — кнопка выключена и подсказка; после сохранения можно публиковать", async () => {
    publishApi([job("done")], { [`PUT ${savePath}`]: (req) => ({ status: 200, body: { ...site().pages[0], blocks: (req.body as { blocks: unknown[] }).blocks } }) });
    await open();
    expect(publishButton().disabled).toBe(false);
    fireEvent.click(within(palette()).getByText("Текст"));
    expect(publishButton().disabled).toBe(true);
    expect(screen.getByText("Сначала сохраните изменения — публикуется сохранённый черновик")).toBeTruthy();
    await act(async () => fireEvent.click(screen.getByText("Сохранить")));
    expect(await screen.findByText("Сохранено")).toBeTruthy();
    expect(publishButton().disabled).toBe(false);
    expect(screen.queryByText(/Сначала сохраните/)).toBeNull();
  });

  it("422 — ошибки правил публикации с названием страницы, кнопка снова доступна", async () => {
    publishApi([], {
      "POST /v1/site/publish": {
        status: 422,
        body: {
          title: "Витрина не прошла проверку",
          status: 422,
          errors: [{ page: "product", blockId: "info", message: "Нужен блок «О товаре и кнопка WB»" }, { message: "Нет ни одного товара на витрине" }],
        },
      },
    });
    await open();
    await act(async () => fireEvent.click(publishButton()));
    expect(screen.getByText("Витрина не прошла проверку").className).toContain("error");
    expect(screen.getByText("Страница товара: Нужен блок «О товаре и кнопка WB»").tagName).toBe("LI");
    expect(screen.getByText("Нет ни одного товара на витрине")).toBeTruthy();
    expect(publishButton().disabled).toBe(false);
    expect(jobCalls()).toHaveLength(0);
  });

  it("задача упала — её причина; без причины — общий текст", async () => {
    publishApi([job("running"), job("failed", { error: "Не удалось собрать страницы товаров" })]);
    await open();
    await act(async () => fireEvent.click(publishButton()));
    await tick();
    await tick();
    expect(await screen.findByText("Не удалось собрать страницы товаров")).toBeTruthy();
    expect(publishButton().disabled).toBe(false);
    cleanup();

    publishApi([job("failed")]);
    await open();
    await act(async () => fireEvent.click(publishButton()));
    await tick();
    expect(await screen.findByText("Публикация не удалась. Попробуйте ещё раз.")).toBeTruthy();
  });

  it("сеть упала — текст ошибки и кнопка снова доступна; задача пропала — тот же текст", async () => {
    const text = "Не удалось опубликовать. Проверьте связь и попробуйте ещё раз.";
    publishApi([], { "POST /v1/site/publish": { status: 0 } });
    await open();
    await act(async () => fireEvent.click(publishButton()));
    expect(screen.getByText(text)).toBeTruthy();
    expect(publishButton().disabled).toBe(false);
    cleanup();

    publishApi([{ status: 404, body: { status: 404 } }]);
    await open();
    await act(async () => fireEvent.click(publishButton()));
    await tick();
    expect(await screen.findByText(text)).toBeTruthy();
  });

  it("401 — выход: при запуске и при опросе задачи", async () => {
    let out = 0;
    publishApi([], { "POST /v1/site/publish": unauthorized });
    render(<Builder me={me as Me} onSignedOut={() => out++} />);
    await screen.findByRole("region", { name: "Холст: Главная" });
    await act(async () => fireEvent.click(publishButton()));
    expect(out).toBe(1);
    cleanup();

    publishApi([unauthorized]);
    render(<Builder me={me as Me} onSignedOut={() => out++} />);
    await screen.findByRole("region", { name: "Холст: Главная" });
    await act(async () => fireEvent.click(publishButton()));
    await tick();
    expect(out).toBe(2);
  });

  it("конструктор закрыли во время публикации — опрос прекращается", async () => {
    publishApi([job("running")]);
    await open();
    await act(async () => fireEvent.click(publishButton()));
    await tick();
    expect(jobCalls()).toHaveLength(1);
    cleanup();
    await act(() => vi.advanceTimersByTimeAsync(5000));
    expect(jobCalls()).toHaveLength(1);
  });
});

// Защитные тесты перед разбором Builder.tsx на модули: поведение вставки, перестановки
// с клавиатуры у краёв, удаления и перетаскивания не должно измениться.
describe("Builder: вставка, перестановка и перетаскивание", () => {
  const key = (code: string, mods: object = {}) => fireEvent.keyDown(window, { code, ...mods });
  const label = (title: string) => within(canvas()).getByRole("button", { name: new RegExp(title) });
  const frame = () => act(() => new Promise((r) => requestAnimationFrame(r)));

  it("нажатие в списке: без выбора — перед подвалом, с выбором — после выбранного", async () => {
    api();
    await open();
    fireEvent.click(within(palette()).getByText("Текст"));
    expect(order()).toEqual(["Шапка", "Сетка товаров", "Текст", "Подвал"]);
    fireEvent.click(label("Шапка"));
    fireEvent.click(within(palette()).getByText("Баннер"));
    expect(order()).toEqual(["Шапка", "Баннер", "Сетка товаров", "Текст", "Подвал"]);
    expect(label("Баннер").getAttribute("aria-pressed")).toBe("true"); // новый блок выбран
  });

  it("Alt+↓ и Alt+↑: без выбора — ничего; у последнего вниз — ничего, фокус на блоке", async () => {
    api();
    await open();
    key("ArrowDown", { altKey: true });
    key("ArrowUp", { altKey: true });
    expect(order()).toEqual(["Шапка", "Сетка товаров", "Подвал"]);
    key("KeyZ", { ctrlKey: true }); // отменять нечего
    expect(order()).toEqual(["Шапка", "Сетка товаров", "Подвал"]);

    fireEvent.click(label("Сетка товаров"));
    key("ArrowDown", { altKey: true });
    expect(order()).toEqual(["Шапка", "Подвал", "Сетка товаров"]);
    await frame();
    expect(document.activeElement).toBe(label("Сетка товаров")); // встал последним — фокус на блоке
    key("ArrowDown", { altKey: true }); // уже последний — ничего
    expect(order()).toEqual(["Шапка", "Подвал", "Сетка товаров"]);
    key("ArrowUp", { altKey: true });
    expect(order()).toEqual(["Шапка", "Сетка товаров", "Подвал"]);
  });

  it("Delete: без выбора и у обязательного блока — ничего не удаляется", async () => {
    api();
    await open();
    key("Delete");
    expect(order()).toEqual(["Шапка", "Сетка товаров", "Подвал"]);
    fireEvent.click(screen.getByText("Страница товара"));
    await screen.findByRole("region", { name: "Холст: Страница товара" });
    fireEvent.click(label("О товаре"));
    key("Delete");
    key("Backspace");
    expect(order()).toEqual(["Шапка", "Галерея", "О товаре", "Подвал"]);
    expect(document.querySelector("[data-sonner-toast]")).toBeNull();
  });

  it("удаление последнего блока: фокус на предыдущий; «Отменить» в уведомлении возвращает блок", async () => {
    api();
    await open();
    fireEvent.click(label("Подвал"));
    fireEvent.click(screen.getByLabelText("Удалить блок"));
    expect(order()).toEqual(["Шапка", "Сетка товаров"]);
    await frame();
    expect(document.activeElement).toBe(label("Сетка товаров"));
    fireEvent.click(screen.getByRole("button", { name: "Отменить" }));
    expect(order()).toEqual(["Шапка", "Сетка товаров", "Подвал"]);
  });

  it("«+» в конце холста; Esc закрывает меню", async () => {
    api();
    await open();
    openMenu(screen.getByLabelText("Вставить блок на место 4"));
    fireEvent.keyDown(screen.getByRole("menu"), { key: "Escape" });
    expect(screen.queryByRole("menu")).toBeNull();
    expect(order()).toEqual(["Шапка", "Сетка товаров", "Подвал"]);
    openMenu(screen.getByLabelText("Вставить блок на место 4"));
    fireEvent.click(within(screen.getByRole("menu")).getByText("Текст"));
    expect(order()).toEqual(["Шапка", "Сетка товаров", "Подвал", "Текст"]);
  });

  it("перетаскивание блока холста на разделитель; отпускание без перетаскивания — ничего", async () => {
    api();
    await open();
    const slots = () => canvas().querySelectorAll(".slot");
    fireEvent.drop(slots()[0], { dataTransfer: {} });
    expect(order()).toEqual(["Шапка", "Сетка товаров", "Подвал"]);

    const footer = canvas().querySelectorAll(".page .block")[2];
    const dt = { setData: () => undefined, dropEffect: "" };
    fireEvent.dragStart(footer, { dataTransfer: dt });
    fireEvent.dragOver(slots()[0], { dataTransfer: dt });
    expect(dt.dropEffect).toBe("move");
    expect(slots()[0].className).toContain("over");
    fireEvent.drop(slots()[0], { dataTransfer: dt });
    expect(order()).toEqual(["Подвал", "Шапка", "Сетка товаров"]);
    expect(label("Подвал").getAttribute("aria-pressed")).toBe("true");
    expect(slots()[0].className).not.toContain("over");
  });
});
