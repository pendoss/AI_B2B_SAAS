// @vitest-environment jsdom
import { calls, catalogPageId, me, mockApi, run, site, siteVersion, type MockResponse, type Route } from "../../../test/fetchMock";
import { act, cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { App } from "../../../app/App";

const MIN = 60_000;
const TOKEN = "eyJhbGciOiJFUzI1NiJ9.payload.signature";
const inMinutes = (m: number) => new Date(Date.now() + m * MIN).toISOString();

function api(current: Record<string, unknown>, extra: Record<string, Route | MockResponse> = {}) {
  mockApi({
    "GET /v1/me": { status: 200, body: current },
    "GET /v1/products": { status: 200, body: { items: [], total: 0 } },
    "GET /v1/sync/runs": { status: 200, body: { items: [run("done")] } },
    "GET /v1/site": { status: 200, body: site() },
    "GET /v1/site/versions": { status: 200, body: { items: [siteVersion(1, { current: true })] } },
    "DELETE /v1/session": { status: 204 },
    ...extra,
  });
}

const pass = (ms: number) => act(() => vi.advanceTimersByTimeAsync(ms));
async function open() {
  render(<App />);
  await pass(100);
}
const notice = () => screen.queryByText(/Сессия закончится в/)?.closest("[role=alert]")?.textContent;
const button = (name: string) => screen.getByRole("button", { name }) as HTMLButtonElement;

async function relogin() {
  const dialog = within(screen.getByRole("dialog"));
  fireEvent.change(dialog.getByLabelText("Токен WB API"), { target: { value: TOKEN } });
  fireEvent.click(dialog.getByRole("button", { name: "Продлить сессию" }));
  await pass(100);
}

beforeEach(() => {
  vi.useFakeTimers();
  window.history.replaceState(null, "", "/");
});
afterEach(() => {
  cleanup();
  vi.useRealTimers();
});

describe("SessionGuard", () => {
  it("напоминает за час, 30 и 15 минут; «Позже» прячет до следующего", async () => {
    api({ ...me, sessionExpiresAt: inMinutes(62) });
    await open();
    expect(notice()).toBeUndefined();
    for (const [wait, text] of [[2, "меньше часа"], [30, "меньше 30 минут"], [15, "меньше 15 минут"]] as const) {
      await pass(wait * MIN);
      expect(notice()).toContain(text);
      fireEvent.click(button("Позже"));
      await pass(MIN / 2);
      expect(notice()).toBeUndefined();
    }
  });

  it("продление поверх конструктора: правки на месте, напоминание ушло", async () => {
    window.history.replaceState(null, "", "/builder");
    const save = vi.fn(() => ({ status: 200, body: site().pages[0] }));
    api({ ...me, sessionExpiresAt: inMinutes(20) }, {
      "POST /v1/session": () => ({ status: 200, body: { ...me, sessionExpiresAt: inMinutes(24 * 60) } }),
      [`PUT /v1/site/pages/${catalogPageId}`]: save,
    });
    await open();
    fireEvent.click(within(screen.getByRole("complementary", { name: "Блоки" })).getByText("Текст"));
    const blocks = () => document.querySelectorAll(".page .block").length;
    const edited = blocks();
    expect(edited).toBe(site().pages[0].blocks.length + 1);

    fireEvent.click(button("Продлить сессию"));
    await relogin();
    expect(calls.find((c) => c.method === "POST" && c.path === "/v1/session")?.body).toEqual({ token: TOKEN });
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(notice()).toBeUndefined();
    expect(blocks()).toBe(edited);
  });

  it("ошибка входа видна в окне, кабинет остаётся", async () => {
    api({ ...me, sessionExpiresAt: inMinutes(20) }, { "POST /v1/session": { status: 502, body: { title: "x", status: 502 } } });
    await open();
    fireEvent.click(button("Продлить сессию"));
    await relogin();
    expect(within(screen.getByRole("dialog")).getByRole("alert").textContent).toMatch(/Wildberries не ответил/);
    fireEvent.click(button("Позже"));
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(screen.getByText("Север")).toBeTruthy();
  });

  it("сессия закончилась: окно входа не закрывается по Esc, «Выйти» — на форму входа", async () => {
    api({ ...me, sessionExpiresAt: inMinutes(1) });
    await open();
    await pass(MIN);
    fireEvent.keyDown(screen.getByRole("dialog"), { key: "Escape" });
    expect(screen.getByRole("heading", { name: "Сессия закончилась" })).toBeTruthy();
    expect(screen.getByText("Север")).toBeTruthy(); // кабинет под окном жив
    fireEvent.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Выйти" }));
    await pass(100);
    expect(screen.getByText("Подключите магазин Wildberries")).toBeTruthy();
  });

  it("продлили в другой вкладке — напоминания нет", async () => {
    let current = { ...me, sessionExpiresAt: inMinutes(62) };
    api(me, { "GET /v1/me": () => ({ status: 200, body: current }) });
    await open();
    current = { ...me, sessionExpiresAt: inMinutes(24 * 60) };
    await pass(3 * MIN);
    expect(notice()).toBeUndefined();
  });

  it("токен WB заканчивается вместе с сессией — просит новый; иначе нет", async () => {
    const sessionExpiresAt = inMinutes(20);
    const hint = /заканчивается вместе с сессией/;
    api({ ...me, sessionExpiresAt, token: { ...me.token, expiresAt: sessionExpiresAt } });
    await open();
    fireEvent.click(button("Продлить сессию"));
    expect(screen.getByText(hint)).toBeTruthy();
    cleanup();
    api({ ...me, sessionExpiresAt, token: { ...me.token, expiresAt: inMinutes(9999) } });
    await open();
    fireEvent.click(button("Продлить сессию"));
    expect(screen.queryByText(hint)).toBeNull();
  });

  it("в демо напоминаний нет", async () => {
    api({ ...me, demo: true, sessionExpiresAt: inMinutes(10) });
    await open();
    expect(notice()).toBeUndefined();
  });
});
