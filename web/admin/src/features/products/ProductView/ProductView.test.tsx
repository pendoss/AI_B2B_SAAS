// @vitest-environment jsdom
import { calls, mockApi, productDetail } from "../../../test/fetchMock";
import { isOn } from "../../../test/kit";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { ProductView } from "./ProductView";

afterEach(cleanup);

const id = productDetail().id;
const path = `/v1/products/${id}`;

describe("ProductView", () => {
  it("показывает товар: название, статус, описание, характеристики, ссылку на WB", async () => {
    mockApi({ [`GET ${path}`]: { status: 200, body: productDetail() } });
    render(<ProductView id={id} onBack={() => undefined} onUnauthorized={() => undefined} />);
    expect(screen.getByText("Загружаем товар…")).toBeTruthy();
    expect(await screen.findByRole("heading", { name: "Куртка зимняя" })).toBeTruthy();
    expect(screen.getByText("Север · Куртки · арт. K-1 · nmID 101")).toBeTruthy();
    expect(isOn(screen.getByRole("switch", { name: "На витрине: Куртка зимняя" }))).toBe(true);
    expect(screen.getByText("Тёплая куртка")).toBeTruthy();
    expect(screen.getByText("Цвет").nextElementSibling?.textContent).toBe("красный, синий");
    expect(screen.getByRole("link", { name: /Открыть на Wildberries/ }).getAttribute("href")).toBe(
      "https://www.wildberries.ru/catalog/101/detail.aspx",
    );
    expect(screen.getByText("Фото: 2")).toBeTruthy();
  });

  it("миниатюра переключает главное фото; скрытое на витрине помечено", async () => {
    mockApi({ [`GET ${path}`]: { status: 200, body: productDetail() } });
    render(<ProductView id={id} onBack={() => undefined} onUnauthorized={() => undefined} />);
    const main = (await screen.findByRole("img", { name: "Куртка зимняя" })) as HTMLImageElement;
    expect(main.src).toBe("https://cdn/1.webp");
    expect(screen.queryByText("Скрыто на витрине")).toBeNull();
    const second = screen.getByRole("button", { name: "Фото 2 из 2, скрыто на витрине" });
    fireEvent.click(second);
    expect((screen.getByRole("img", { name: "Куртка зимняя" }) as HTMLImageElement).src).toBe("https://cdn/2.webp");
    expect(second.getAttribute("aria-pressed")).toBe("true");
    expect(screen.getByText("Скрыто на витрине")).toBeTruthy();
  });

  it("фото не загрузилось — текст вместо битой картинки; другое фото грузится заново", async () => {
    mockApi({ [`GET ${path}`]: { status: 200, body: productDetail() } });
    render(<ProductView id={id} onBack={() => undefined} onUnauthorized={() => undefined} />);
    fireEvent.error(await screen.findByRole("img", { name: "Куртка зимняя" }));
    expect(screen.getByText("Не удалось загрузить фото")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: /Фото 2 из 2/ }));
    expect((screen.getByRole("img", { name: "Куртка зимняя" }) as HTMLImageElement).src).toBe("https://cdn/2.webp");
  });

  it("без фото, описания и характеристик — понятные заглушки; снятый с продажи", async () => {
    const body = productDetail({ photos: [], description: "", characteristics: [], status: "archived" });
    mockApi({ [`GET ${path}`]: { status: 200, body } });
    render(<ProductView id={id} onBack={() => undefined} onUnauthorized={() => undefined} />);
    expect(await screen.findByText("Нет фото")).toBeTruthy();
    expect(screen.getByText("Описания нет.")).toBeTruthy();
    expect(screen.getByText("Характеристик нет.")).toBeTruthy();
    expect((screen.getByRole("switch", { name: "Снят с продажи: Куртка зимняя" }) as HTMLInputElement).disabled).toBe(true);
  });

  it("404 — товар не найден", async () => {
    mockApi({ [`GET ${path}`]: { status: 404, body: { title: "Товар не найден", status: 404 } } });
    render(<ProductView id={id} onBack={() => undefined} onUnauthorized={() => undefined} />);
    expect(await screen.findByText(/Товар не найден/)).toBeTruthy();
  });

  it("сбой сети — ошибка и повтор запроса", async () => {
    let up = false;
    mockApi({ [`GET ${path}`]: () => (up ? { status: 200, body: productDetail() } : { status: 0 }) });
    render(<ProductView id={id} onBack={() => undefined} onUnauthorized={() => undefined} />);
    expect(await screen.findByText("Не удалось загрузить товар.")).toBeTruthy();
    up = true;
    fireEvent.click(screen.getByText("Попробовать ещё раз"));
    expect(await screen.findByRole("heading", { name: "Куртка зимняя" })).toBeTruthy();
    expect(calls.filter((c) => c.path === path)).toHaveLength(2);
  });

  it("401 — выход из кабинета; «← Все товары» — назад", async () => {
    mockApi({ [`GET ${path}`]: { status: 401, body: { title: "Войдите по токену WB", status: 401 } } });
    const onUnauthorized = vi.fn();
    const onBack = vi.fn();
    render(<ProductView id={id} onBack={onBack} onUnauthorized={onUnauthorized} />);
    await vi.waitFor(() => expect(onUnauthorized).toHaveBeenCalledTimes(1));
    fireEvent.click(screen.getByText("← Все товары"));
    expect(onBack).toHaveBeenCalled();
  });

  it("переключатель: сразу на экране, ответ сервера на месте; ошибка — назад и текст; onVisible после успеха", async () => {
    let fail = false;
    mockApi({
      [`GET ${path}`]: { status: 200, body: productDetail() },
      [`PATCH ${path}`]: (req) => (fail ? { status: 500, body: { title: "Ошибка сервера", status: 500 } } : { status: 200, body: productDetail(req.body as Record<string, unknown>) }),
    });
    const onVisible = vi.fn();
    render(<ProductView id={id} onBack={() => undefined} onUnauthorized={() => undefined} onVisible={onVisible} />);
    const sw = () => screen.getByRole("switch", { name: "На витрине: Куртка зимняя" }) as HTMLInputElement;
    await screen.findByRole("heading", { name: "Куртка зимняя" });
    fireEvent.click(sw());
    expect(isOn(sw())).toBe(false);
    await vi.waitFor(() => expect(onVisible).toHaveBeenCalledWith(id, false));

    fail = true;
    fireEvent.click(sw());
    expect(isOn(sw())).toBe(true);
    expect(await screen.findByText("Ошибка сервера")).toBeTruthy();
    expect(isOn(sw())).toBe(false);
    expect(onVisible).toHaveBeenCalledTimes(1);
  });

  it("401 при переключении — выход из кабинета", async () => {
    mockApi({ [`GET ${path}`]: { status: 200, body: productDetail() }, [`PATCH ${path}`]: { status: 401, body: { title: "x", status: 401 } } });
    const onUnauthorized = vi.fn();
    render(<ProductView id={id} onBack={() => undefined} onUnauthorized={onUnauthorized} />);
    fireEvent.click(await screen.findByRole("switch", { name: "На витрине: Куртка зимняя" }));
    await vi.waitFor(() => expect(onUnauthorized).toHaveBeenCalledTimes(1));
  });
});
