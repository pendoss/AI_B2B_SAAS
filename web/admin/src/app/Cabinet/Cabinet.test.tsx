// @vitest-environment jsdom
import { calls, catalogPageId, me, mockApi, product, run, site, siteVersion, type MockResponse, type Route } from "../../test/fetchMock";
import { act, cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { Me } from "../../shared/api/client";
import { Cabinet } from "./Cabinet";

function api(extra: Record<string, Route | MockResponse> = {}) {
  mockApi({
    "GET /v1/products": { status: 200, body: { items: [], total: 0 } },
    "GET /v1/sync/runs": { status: 200, body: { items: [run("done")] } },
    "GET /v1/site": { status: 200, body: site() },
    "GET /v1/site/versions": { status: 200, body: { items: [siteVersion(1, { current: true })] } },
    ...extra,
  });
}

beforeEach(() => {
  window.history.replaceState(null, "", "/");
  api();
});
afterEach(cleanup);

const tab = (name: string) => within(screen.getByRole("navigation", { name: "Разделы кабинета" })).getByRole("link", { name });

describe("Cabinet", () => {
  it("шапка: магазин, токен, предупреждение о сроке", async () => {
    render(<Cabinet me={{ ...me, token: { ...me.token, status: "expiring" } } as Me} onSignedOut={() => undefined} />);
    expect(screen.getByText("Север")).toBeTruthy();
    expect(screen.getByText(/токен …abcd · скоро истекает/)).toBeTruthy();
    expect(await screen.findByText("Товаров не найдено.")).toBeTruthy();
  });

  it("демо: плашка вместо токена, «Подключить свой магазин» — выход на экран входа", async () => {
    api({ "DELETE /v1/session": { status: 204 } });
    const out = vi.fn();
    render(<Cabinet me={{ ...me, shopName: "Demo", demo: true, token: { ...me.token, status: "expired" } } as Me} onSignedOut={out} />);
    expect(screen.getByText(/· демо/)).toBeTruthy();
    expect(screen.queryByText(/токен …/)).toBeNull();
    expect(screen.getByRole("note").textContent).toContain("изменения не сохраняются");
    await act(async () => fireEvent.click(screen.getByRole("button", { name: "Подключить свой магазин" })));
    expect(out).toHaveBeenCalled();
    expect(calls.some((c) => c.method === "DELETE" && c.path === "/v1/session")).toBe(true);
  });

  it("вкладки: переход в конструктор и обратно, раздел остаётся смонтированным", async () => {
    render(<Cabinet me={me as Me} onSignedOut={() => undefined} />);
    expect(tab("Товары").getAttribute("aria-current")).toBe("page");

    fireEvent.click(tab("Конструктор"));
    expect(window.location.pathname).toBe("/builder");
    expect(await screen.findByRole("region", { name: "Холст: Главная" })).toBeTruthy();
    expect(tab("Конструктор").getAttribute("aria-current")).toBe("page");
    expect(screen.getByText("Товаров не найдено.").closest("[hidden]")).toBeTruthy(); // товары скрыты, но не размонтированы

    fireEvent.click(tab("Товары"));
    expect(window.location.pathname).toBe("/");
    expect(screen.getByRole("region", { name: "Холст: Главная", hidden: true }).closest("[hidden]")).toBeTruthy();
  });

  it("прямая ссылка на конструктор открывает его сразу", async () => {
    window.history.replaceState(null, "", "/builder/product");
    render(<Cabinet me={me as Me} onSignedOut={() => undefined} />);
    expect(await screen.findByRole("region", { name: "Холст: Страница товара" })).toBeTruthy();
  });

  it("вкладка «Версии»: открывается по ссылке и вкладкой, при каждом возврате список свежий", async () => {
    window.history.replaceState(null, "", "/versions");
    render(<Cabinet me={me as Me} onSignedOut={() => undefined} />);
    expect(await screen.findByRole("heading", { name: "Версии витрины" })).toBeTruthy();
    expect(tab("Версии").getAttribute("aria-current")).toBe("page");
    expect(calls.some((c) => c.path === "/v1/products")).toBe(false); // «Товары» не открывали — не грузятся

    fireEvent.click(tab("Товары"));
    expect(await screen.findByText("Товаров не найдено.")).toBeTruthy();
    expect(screen.getByRole("heading", { name: "Версии витрины", hidden: true }).closest("[hidden]")).toBeTruthy();

    fireEvent.click(tab("Версии"));
    expect(window.location.pathname).toBe("/versions");
    await act(async () => new Promise((r) => setTimeout(r, 10)));
    expect(calls.filter((c) => c.path === "/v1/site/versions")).toHaveLength(3); // статус в шапке и два открытия раздела
  });

  it("«?» и команда в меню открывают горячие клавиши", async () => {
    render(<Cabinet me={me as Me} onSignedOut={() => undefined} />);
    fireEvent.keyDown(window, { code: "Slash", shiftKey: true });
    expect(await screen.findByRole("heading", { name: "Горячие клавиши" })).toBeTruthy();
    expect(within(screen.getByRole("dialog")).getByRole("heading", { name: "Товары" })).toBeTruthy(); // сочетания открытого раздела
    fireEvent.click(screen.getByRole("button", { name: "Закрыть" }));
    expect(screen.queryByRole("heading", { name: "Горячие клавиши" })).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: /^Команды/ }));
    fireEvent.click(screen.getByRole("option", { name: /Горячие клавиши/ }));
    expect(screen.getByRole("heading", { name: "Горячие клавиши" })).toBeTruthy();
  });

  describe("статус витрины в шапке", () => {
    const url = "https://sever.wbsite.larek.tech";
    const published = (versions: unknown[], extra: Record<string, unknown> = {}) =>
      api({ "GET /v1/site": { status: 200, body: { ...site(), status: "published", url, ...extra } }, "GET /v1/site/versions": { status: 200, body: { items: versions } } });
    const header = () => within(screen.getByRole("banner"));
    const status = async (text: string) => {
      const s = within(header().getByRole("status"));
      await s.findByText(text);
      return s;
    };
    const render_ = (onSignedOut = () => undefined) => render(<Cabinet me={me as Me} onSignedOut={onSignedOut} />);

    it("черновик — «Витрина ещё не опубликована» ведёт в конструктор", async () => {
      render_();
      fireEvent.click((await status("Витрина ещё не опубликована")).getByRole("link"));
      expect(window.location.pathname).toBe("/builder");
      expect(header().getByText("Витрина ещё не опубликована").tagName).toBe("SPAN"); // уже в конструкторе — не ссылка
    });

    it("опубликована, новых правок нет — ссылка на витрину в новой вкладке и номер версии", async () => {
      published([siteVersion(4, { current: true }), siteVersion(3)]); // версия 4 — 14 ноября, страницы сохранены 13-го
      render_();
      const s = await status("версия 4");
      const link = s.getByRole("link", { name: "Витрина работает ↗" });
      expect([link.getAttribute("href"), link.getAttribute("target")]).toEqual([url, "_blank"]);
      expect(s.queryByText("Есть неопубликованные изменения")).toBeNull();
    });

    it("черновик новее текущей версии — «Есть неопубликованные изменения» ведёт в конструктор", async () => {
      published([siteVersion(2, { current: true })]);
      render_();
      const s = await status("Есть неопубликованные изменения");
      expect(s.getByRole("link", { name: "Витрина работает ↗" })).toBeTruthy();
      fireEvent.click(s.getByRole("link", { name: "Есть неопубликованные изменения" }));
      expect(window.location.pathname).toBe("/builder");
    });

    it("снята — «Витрина снята с публикации» ведёт в «Версии»; адреса нет — без ссылки", async () => {
      api({ "GET /v1/site": { status: 200, body: { ...site(), status: "unpublished" } } });
      render_();
      fireEvent.click((await status("Витрина снята с публикации")).getByRole("link"));
      expect(window.location.pathname).toBe("/versions");
      cleanup();
      published([], { url: undefined });
      render_();
      expect((await status("Витрина работает")).queryByRole("link")).toBeNull();
    });

    it("401 — выход; сбой — строка пустая", async () => {
      const out = vi.fn();
      api({ "GET /v1/site/versions": { status: 401, body: { title: "unauthorized", status: 401 } } });
      render_(out);
      await vi.waitFor(() => expect(out).toHaveBeenCalled());
      cleanup();
      api({ "GET /v1/site": { status: 500, body: { title: "x", status: 500 } } });
      render_();
      await act(async () => new Promise((r) => setTimeout(r, 10)));
      expect(header().getByRole("status").textContent).toBe("");
    });

    it("после сохранения и публикации в конструкторе статус обновляется сам", async () => {
      vi.useFakeTimers({ shouldAdvanceTime: true });
      window.history.replaceState(null, "", "/builder");
      const jobId = "0192f3c4-0000-7000-8000-0000000000j1";
      let [live, saved] = [false, "2026-11-13T12:00:00Z"];
      const current = () => ({ ...site(), status: live ? "published" : "draft", url, pages: site().pages.map((p) => ({ ...p, updatedAt: saved })) });
      api({
        "GET /v1/products": { status: 200, body: { items: [], total: 0 } },
        "GET /v1/site": () => ({ status: 200, body: current() }),
        "GET /v1/site/versions": () => ({ status: 200, body: { items: live ? [siteVersion(4, { current: true })] : [] } }),
        "POST /v1/site/publish": () => ((live = true), { status: 202, body: { jobId } }),
        [`GET /v1/jobs/${jobId}`]: { status: 200, body: { id: jobId, kind: "publish_site", status: "done", createdAt: "2026-11-14T12:00:00Z" } },
        [`PUT /v1/site/pages/${catalogPageId}`]: (req) => ((saved = "2026-11-20T12:00:00Z"), { status: 200, body: { ...site().pages[0], ...(req.body as object), updatedAt: saved } }),
      });
      render_();
      await status("Витрина ещё не опубликована");
      await act(async () => fireEvent.click(await screen.findByRole("button", { name: "Опубликовать" })));
      await act(() => vi.advanceTimersByTimeAsync(1000));
      expect(await (await status("версия 4")).findByRole("link", { name: "Витрина работает ↗" })).toBeTruthy();

      fireEvent.click(within(screen.getByRole("complementary", { name: "Блоки" })).getByText("Баннер"));
      await act(async () => fireEvent.click(screen.getByRole("button", { name: "Сохранить" })));
      expect(await status("Есть неопубликованные изменения")).toBeTruthy();
      vi.useRealTimers();
    });
  });

  describe("меню команд", () => {
    const open = (mods: Record<string, boolean> = { ctrlKey: true }) => fireEvent.keyDown(window, { code: "KeyK", ...mods });
    const input = () => screen.getByRole("combobox", { name: "Команда" });
    const options = () => screen.getAllByRole("option").map((o) => o.textContent);

    it("Ctrl+K (и из поля ввода) открывает, Esc закрывает; есть в «?» и в шапке", async () => {
      render(<Cabinet me={me as Me} onSignedOut={() => undefined} />);
      await screen.findByText("Товаров не найдено.");
      open({ metaKey: true }); // ⌘ — только на Mac, в jsdom это Ctrl
      expect(screen.queryByRole("combobox")).toBeNull();
      fireEvent.keyDown(screen.getByLabelText("Поиск товаров"), { code: "KeyK", ctrlKey: true });
      expect(document.activeElement).toBe(input());
      fireEvent.keyDown(input(), { key: "Escape" });
      expect(screen.queryByRole("combobox")).toBeNull();

      fireEvent.click(screen.getByRole("button", { name: /^Команды/ }));
      expect(options()).toEqual(["Перейти: Конструктор", "Перейти: Версии", "Горячие клавиши?"]);
      fireEvent.change(input(), { target: { value: "горяч" } });
      fireEvent.keyDown(input(), { key: "Enter" });
      expect(screen.getByRole("heading", { name: "Горячие клавиши" })).toBeTruthy();
      expect(screen.getByText("Меню команд")).toBeTruthy(); // ⌘K в списке горячих клавиш
    });

    it("стрелки и Enter: переход в раздел; «Открыть витрину» — в новой вкладке", async () => {
      api({
        "GET /v1/site": { status: 200, body: { ...site(), status: "published", url: "https://sever.wbsite.larek.tech" } },
      });
      const opened = vi.spyOn(window, "open").mockReturnValue(null);
      render(<Cabinet me={me as Me} onSignedOut={() => undefined} />);
      await screen.findByText(/версия 1/);
      open();
      expect(options()).toEqual(["Перейти: Конструктор", "Перейти: Версии", "Открыть витрину ↗", "Горячие клавиши?"]);
      fireEvent.keyDown(input(), { key: "ArrowDown" });
      fireEvent.keyDown(input(), { key: "Enter" });
      expect(window.location.pathname).toBe("/versions");
      expect(await screen.findByRole("heading", { name: "Версии витрины" })).toBeTruthy();

      open();
      expect(options()[0]).toBe("Перейти: Товары");
      fireEvent.change(input(), { target: { value: "витрину" } });
      fireEvent.keyDown(input(), { key: "Enter" });
      expect(opened).toHaveBeenCalledWith("https://sever.wbsite.larek.tech", "_blank", "noreferrer");
      opened.mockRestore();
    });

    it("в «Товарах»: показать или скрыть все, перейти к загруженному товару; в конструкторе — сохранить и опубликовать", async () => {
      window.scrollTo = vi.fn() as unknown as typeof window.scrollTo;
      api({
        "GET /v1/products": { status: 200, body: { items: [product(2), product(1)], total: 2 } },
        "POST /v1/products/bulk": { status: 200, body: { changed: 2 } },
      });
      render(<Cabinet me={me as Me} onSignedOut={() => undefined} />);
      await screen.findByText("Товар 2");
      open();
      expect(options().slice(0, 4)).toEqual(["Показать все товары", "Скрыть все товары", "Перейти к товару: Товар 2", "Перейти к товару: Товар 1"]);
      fireEvent.keyDown(input(), { key: "Enter" });
      await vi.waitFor(() => expect(calls.find((c) => c.path === "/v1/products/bulk")?.body).toEqual({ all: true, visible: true }));
      open();
      fireEvent.change(input(), { target: { value: "товар 1" } });
      fireEvent.keyDown(input(), { key: "Enter" });
      expect(window.location.pathname).toBe(`/products/${product(1).id}`);

      fireEvent.click(tab("Конструктор"));
      await screen.findByRole("region", { name: "Холст: Главная" });
      open();
      expect(options()[0]).toBe("Опубликовать витрину"); // правок нет — сохранять нечего
      fireEvent.keyDown(input(), { key: "Escape" });
      fireEvent.click(within(screen.getByRole("complementary", { name: "Блоки" })).getByText("Баннер"));
      open();
      expect(options()[0]).toBe("Сохранить страницуCtrl+S");
      expect(options()).not.toContain("Опубликовать витрину"); // сначала сохранить
    });
  });
});
