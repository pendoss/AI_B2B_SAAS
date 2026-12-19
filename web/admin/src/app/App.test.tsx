// @vitest-environment jsdom
import { calls, me, mockApi, run } from "../test/fetchMock";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { App } from "./App";

afterEach(cleanup);

// Защитные тесты: фиксируют поведение App до рефакторинга (переходы между экранами).
describe("App", () => {
  it("пока ждём /v1/me — показывает загрузку", () => {
    mockApi({ "GET /v1/me": { status: 401 } });
    render(<App />);
    expect(screen.getByText("Загружаем…")).toBeTruthy();
  });

  it("без сессии показывает форму входа", async () => {
    mockApi({ "GET /v1/me": { status: 401 } });
    render(<App />);
    expect(await screen.findByText("Подключите магазин Wildberries")).toBeTruthy();
  });

  it("с сессией сразу открывает товары", async () => {
    mockApi({
      "GET /v1/me": { status: 200, body: me },
      "GET /v1/products": { status: 200, body: { items: [], total: 0 } },
      "GET /v1/sync/runs": { status: 200, body: { items: [run("done")] } },
    });
    render(<App />);
    expect(await screen.findByText("Север")).toBeTruthy();
  });

  it("сервис недоступен — понятная ошибка", async () => {
    mockApi({ "GET /v1/me": { status: 500, body: { title: "x", status: 500 } } });
    render(<App />);
    expect(await screen.findByText(/Не удалось связаться с сервисом/)).toBeTruthy();
  });

  it("сеть упала — та же ошибка", async () => {
    mockApi({ "GET /v1/me": { status: 0 } });
    render(<App />);
    expect(await screen.findByText(/Не удалось связаться с сервисом/)).toBeTruthy();
  });

  it("выход возвращает на форму входа", async () => {
    mockApi({
      "GET /v1/me": { status: 200, body: me },
      "GET /v1/products": { status: 200, body: { items: [], total: 0 } },
      "GET /v1/sync/runs": { status: 200, body: { items: [run("done")] } },
      "DELETE /v1/session": { status: 204 },
    });
    render(<App />);
    fireEvent.click(await screen.findByText("Выйти"));
    expect(await screen.findByText("Подключите магазин Wildberries")).toBeTruthy();
    await waitFor(() => expect(calls.some((c) => c.method === "DELETE" && c.path === "/v1/session")).toBe(true));
  });
});
