// @vitest-environment jsdom
import { calls, mockApi } from "../../../test/fetchMock";
import { act, cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { ProductReviews } from "./ProductReviews";

afterEach(cleanup);

const productId = "00000000-0000-7000-8000-000000000101";
const list = `GET /v1/products/${productId}/reviews`;

function review(n: number, extra: Record<string, unknown> = {}) {
  return {
    id: `00000000-0000-7000-8000-00000000e00${n}`,
    rating: 5,
    text: `Отзыв ${n}`,
    createdAt: "2026-12-01T10:00:00Z",
    status: "pending",
    pinned: false,
    ...extra,
  };
}

const show = (onUnauthorized = () => undefined, reviewsVisible = true, onVisible = (_: boolean) => undefined as void) =>
  render(<ProductReviews product={{ id: productId, reviewsVisible }} onVisible={onVisible} onUnauthorized={onUnauthorized} />);
const item = (text: string) => screen.getByText(text).closest("li") as HTMLElement;

describe("ProductReviews", () => {
  it("список: оценка, тексты, автор и дата, ответ, статус; счётчики", async () => {
    const r = review(1, { rating: 4, pros: "Тёплая", cons: "Маломерит", author: "Анна", answer: "Спасибо!", status: "shown", pinned: true });
    mockApi({ [list]: { status: 200, body: { items: [r, review(2, { status: "hidden" })], total: 2, shown: 1 } } });
    show();
    expect(screen.getByText("Загружаем отзывы…")).toBeTruthy();
    expect(await screen.findByText(/Всего 2, скрыто 1/)).toBeTruthy();
    const first = within(item("Отзыв 1"));
    expect(first.getByRole("img", { name: "Оценка 4 из 5" })).toBeTruthy();
    expect(first.getByText("Закреплён")).toBeTruthy();
    expect(first.getByText("Анна · 1 декабря 2026 г.")).toBeTruthy();
    expect(item("Отзыв 1").textContent).toContain("Достоинства: Тёплая");
    expect(item("Отзыв 1").textContent).toContain("Ваш ответ на WB: Спасибо!");
    expect(first.getByRole("button", { name: "Открепить" })).toBeTruthy();
    expect(within(item("Отзыв 2")).getByText("Скрыт")).toBeTruthy();
    expect(within(item("Отзыв 2")).queryByRole("button", { name: "Скрыть" })).toBeNull();
  });

  it("новый виден сразу: закрепить, скрыть, вернуть — на экране и в запросе; счётчик скрытых меняется", async () => {
    const r = review(1);
    mockApi({
      [list]: { status: 200, body: { items: [r], total: 1, shown: 1 } },
      [`PATCH /v1/reviews/${r.id}`]: ({ body }) => ({ status: 200, body: { ...r, ...(body as object), pinned: (body as { pinned: boolean }).pinned } }),
    });
    show();
    await screen.findByText("Отзыв 1");
    expect(screen.queryByRole("button", { name: "Показать на витрине" })).toBeNull();
    await act(async () => fireEvent.click(screen.getByRole("button", { name: "Закрепить первым" })));
    expect(screen.getByText("Закреплён")).toBeTruthy();
    expect(screen.getByText(/скрыто 0/)).toBeTruthy();
    await act(async () => fireEvent.click(screen.getByRole("button", { name: "Скрыть" })));
    expect(screen.getByText(/скрыто 1/)).toBeTruthy();
    await act(async () => fireEvent.click(screen.getByRole("button", { name: "Показать на витрине" })));
    expect(screen.getByText(/скрыто 0/)).toBeTruthy();
    expect(calls.filter((c) => c.method === "PATCH").map((c) => c.body)).toEqual([
      { status: "shown", pinned: true },
      { status: "hidden", pinned: false },
      { status: "shown", pinned: false },
    ]);
  });

  it("отзывы товара выключены — список не нужен, переключатель включает их обратно", async () => {
    mockApi({ [list]: { status: 200, body: { items: [review(1)], total: 1, shown: 1 } } });
    const onVisible = vi.fn();
    show(undefined, false, onVisible);
    const toggle = screen.getByRole("switch", { name: "Показывать отзывы этого товара на витрине" });
    await vi.waitFor(() => expect(screen.queryByText("Загружаем отзывы…")).toBeNull());
    expect(screen.queryByText("Отзыв 1")).toBeNull();
    fireEvent.click(toggle);
    expect(onVisible).toHaveBeenCalledWith(true);
  });

  it("ошибка модерации — статус назад и текст", async () => {
    const r = review(1);
    mockApi({
      [list]: { status: 200, body: { items: [r], total: 1, shown: 1 } },
      [`PATCH /v1/reviews/${r.id}`]: { status: 500, body: { title: "Сервер недоступен", status: 500 } },
    });
    show();
    await screen.findByText("Отзыв 1");
    await act(async () => fireEvent.click(screen.getByRole("button", { name: "Скрыть" })));
    expect(screen.queryByText("Скрыт")).toBeNull();
    expect(screen.getByText(/скрыто 0/)).toBeTruthy();
    expect(screen.getByRole("status").textContent).not.toBe("");
  });

  it("«Показать ещё» догружает следующую страницу", async () => {
    mockApi({
      [list]: ({ query }) => ({
        status: 200,
        body: { items: query.get("offset") === "0" ? [review(1)] : [review(2)], total: 2, shown: 0 },
      }),
    });
    show();
    await screen.findByText("Отзыв 1");
    await act(async () => fireEvent.click(screen.getByRole("button", { name: "Показать ещё" })));
    expect(screen.getByText("Отзыв 2")).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Показать ещё" })).toBeNull();
  });

  it("ошибка догрузки — текст, загруженное остаётся", async () => {
    mockApi({
      [list]: ({ query }) => (query.get("offset") === "0" ? { status: 200, body: { items: [review(1)], total: 2, shown: 0 } } : { status: 500 }),
    });
    show();
    await screen.findByText("Отзыв 1");
    await act(async () => fireEvent.click(screen.getByRole("button", { name: "Показать ещё" })));
    expect(screen.getByText("Отзыв 1")).toBeTruthy();
    expect(screen.getByText("Не удалось загрузить ещё отзывы. Попробуйте ещё раз.")).toBeTruthy();
  });

  it("отзывов нет — подсказка; ошибка — «Попробовать ещё раз»; 401 — выход", async () => {
    mockApi({ [list]: { status: 200, body: { items: [], total: 0, shown: 0 } } });
    show();
    expect(await screen.findByText(/Отзывов пока нет/)).toBeTruthy();
    cleanup();

    let fail = true;
    mockApi({ [list]: () => (fail ? { status: 500 } : { status: 200, body: { items: [review(1)], total: 1, shown: 0 } }) });
    show();
    expect(await screen.findByText("Не удалось загрузить отзывы.")).toBeTruthy();
    fail = false;
    await act(async () => fireEvent.click(screen.getByRole("button", { name: "Попробовать ещё раз" })));
    expect(screen.getByText("Отзыв 1")).toBeTruthy();
    cleanup();

    const out = vi.fn();
    mockApi({ [list]: { status: 401 } });
    show(out);
    await vi.waitFor(() => expect(out).toHaveBeenCalled());
  });
});
