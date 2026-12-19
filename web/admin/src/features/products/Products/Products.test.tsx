// @vitest-environment jsdom
import { calls, mockApi, product, productDetail, run, type MockResponse, type Route } from "../../../test/fetchMock";
import { isOn } from "../../../test/kit";
import { act, cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { Products } from "./Products";

beforeEach(() => {
  vi.useFakeTimers({ shouldAdvanceTime: true });
  window.history.replaceState(null, "", "/");
  window.scrollTo = vi.fn() as unknown as typeof window.scrollTo; // в jsdom не реализован
});
afterEach(() => {
  cleanup();
  vi.useRealTimers();
});

const productCalls = () => calls.filter((c) => c.path === "/v1/products");
const sw = (title: string) => screen.getByRole("switch", { name: new RegExp(`: ${title}$`) }) as HTMLInputElement;

function listApi(extra: Record<string, Route | MockResponse> = {}) {
  mockApi({
    "GET /v1/products": { status: 200, body: { items: [product(2), product(1, { visible: true }), product(3, { status: "archived" })], total: 3 } },
    "GET /v1/sync/runs": { status: 200, body: { items: [run("done")] } },
    ...extra,
  });
}

// Защитные тесты экрана товаров: список, «Показать ещё», поиск, опрос импорта, 401.
describe("Products", () => {
  it("показывает статус импорта и карточки", async () => {
    mockApi({
      "GET /v1/products": { status: 200, body: { items: [product(2, { brand: "Север", vendorCode: "K-1", visible: true }), product(1, { status: "archived" })], total: 2 } },
      "GET /v1/sync/runs": { status: 200, body: { items: [run("done", { added: 2 })] } },
    });
    render(<Products onSignedOut={() => undefined} />);
    expect(await screen.findByText("Товар 2")).toBeTruthy();
    expect(screen.getByText("Импорт завершён: добавлено 2, обновлено 0")).toBeTruthy();
    expect(screen.getByText("Показано 2 из 2")).toBeTruthy();
    expect(screen.getByText(/Север · арт. K-1 · nmID 2/)).toBeTruthy();
    expect(isOn(sw("Товар 2"))).toBe(true);
    expect(sw("Товар 1").disabled).toBe(true); // архивный — не показать
    expect(screen.getByRole("switch", { name: "Снят с продажи: Товар 1" })).toBeTruthy();
    expect(screen.getAllByText("Нет фото")).toHaveLength(2);
    expect(productCalls()[0].query.get("limit")).toBe("50");
  });

  it("«Показать ещё» запрашивает следующую страницу по курсору и дописывает список", async () => {
    mockApi({
      "GET /v1/products": ({ query }) =>
        query.get("cursor") === "51"
          ? { status: 200, body: { items: [product(50)], total: 2 } }
          : { status: 200, body: { items: [product(51)], total: 2, nextCursor: "51" } },
      "GET /v1/sync/runs": { status: 200, body: { items: [run("done")] } },
    });
    render(<Products onSignedOut={() => undefined} />);
    fireEvent.click(await screen.findByText("Показать ещё"));
    expect(await screen.findByText("Товар 50")).toBeTruthy();
    expect(screen.getByText("Товар 51")).toBeTruthy();
    expect(screen.queryByText("Показать ещё")).toBeNull();
  });

  it("поиск сбрасывает список и отправляет q без пробелов", async () => {
    mockApi({
      "GET /v1/products": ({ query }) =>
        query.get("q") === "куртка"
          ? { status: 200, body: { items: [product(7)], total: 1 } }
          : { status: 200, body: { items: [], total: 0 } },
      "GET /v1/sync/runs": { status: 200, body: { items: [run("done")] } },
    });
    render(<Products onSignedOut={() => undefined} />);
    expect(await screen.findByText("Товаров не найдено.")).toBeTruthy();
    fireEvent.change(screen.getByPlaceholderText("Название, артикул или nmID"), { target: { value: "  куртка " } });
    fireEvent.click(screen.getByText("Найти"));
    expect(await screen.findByText("Товар 7")).toBeTruthy();
    expect(productCalls()[productCalls().length - 1].query.get("cursor")).toBeNull();
  });

  it("пока импорт идёт — опрашивает статус и перезагружает список после окончания", async () => {
    let state: "running" | "done" = "running";
    mockApi({
      "GET /v1/products": () =>
        state === "running" ? { status: 200, body: { items: [], total: 0 } } : { status: 200, body: { items: [product(3)], total: 1 } },
      "GET /v1/sync/runs": () => ({ status: 200, body: { items: [run(state)] } }),
    });
    render(<Products onSignedOut={() => undefined} />);
    expect(await screen.findByText("Товары появятся здесь по мере загрузки.")).toBeTruthy();
    expect(screen.getByText("Загружаем карточки с Wildberries…")).toBeTruthy();
    state = "done";
    await act(() => vi.advanceTimersByTimeAsync(3000));
    expect(await screen.findByText("Товар 3")).toBeTruthy();
    const polls = calls.filter((c) => c.path === "/v1/sync/runs").length;
    await act(() => vi.advanceTimersByTimeAsync(9000));
    expect(calls.filter((c) => c.path === "/v1/sync/runs").length).toBe(polls); // после окончания не опрашивает
  });

  it("«Обновить карточки» — новый импорт и свежий список; отзывы ждут лимита WB — кнопка выключена", async () => {
    const fresh = "0192f3c4-0000-7000-8000-000000000002";
    const runs = [run("done"), run("running", { id: "r", kind: "reviews", added: 30, nextAt: "2026-12-19T14:20:00" })];
    listApi({
      "GET /v1/sync/runs": () => ({ status: 200, body: { items: runs } }),
      "POST /v1/sync/runs": () => (runs.unshift(run("done", { id: fresh, added: 1 })), { status: 202, body: { jobId: fresh } }),
    });
    render(<Products onSignedOut={() => undefined} />);
    expect(await screen.findByText(/добавлено 30. Wildberries разрешит продолжить в 14:20/)).toBeTruthy();
    expect((screen.getByRole("button", { name: "Обновить отзывы" }) as HTMLButtonElement).disabled).toBe(true);
    const lists = () => calls.filter((c) => c.path === "/v1/products").length;
    const before = lists();
    fireEvent.click(screen.getByRole("button", { name: "Обновить карточки" }));
    expect((screen.getByRole("button", { name: "Обновить карточки" }) as HTMLButtonElement).disabled).toBe(true);
    expect(await screen.findByText("Импорт завершён: добавлено 1, обновлено 0")).toBeTruthy();
    expect(calls.find((c) => c.method === "POST")?.body).toEqual({ kind: "cards" });
    await vi.waitFor(() => expect(lists()).toBe(before + 1));
    expect((screen.getByRole("button", { name: "Обновить карточки" }) as HTMLButtonElement).disabled).toBe(false);
  });

  it("обновление не запустилось — текст, кнопка снова доступна; 401 — выход", async () => {
    let status = 403;
    listApi({ "POST /v1/sync/runs": () => ({ status, body: { title: "Это демо-магазин", status } }) });
    const out = vi.fn();
    render(<Products onSignedOut={out} />);
    await screen.findByText("Товар 2");
    const button = screen.getByRole("button", { name: "Обновить отзывы" }) as HTMLButtonElement;
    fireEvent.click(button);
    expect((await screen.findByRole("alert")).textContent).toBe("Это демо-магазин");
    expect(button.disabled).toBe(false);
    status = 401;
    fireEvent.click(button);
    await vi.waitFor(() => expect(out).toHaveBeenCalled());
  });

  it("импорт упал — текст ошибки", async () => {
    mockApi({
      "GET /v1/products": { status: 200, body: { items: [], total: 0 } },
      "GET /v1/sync/runs": { status: 200, body: { items: [run("failed")] } },
    });
    render(<Products onSignedOut={() => undefined} />);
    const p = await screen.findByText(/Импорт прервался/);
    expect(p.className).toBe("error");
  });

  it("ошибка загрузки списка — сообщение", async () => {
    mockApi({
      "GET /v1/products": { status: 500, body: { title: "x", status: 500 } },
      "GET /v1/sync/runs": { status: 200, body: { items: [] } },
    });
    render(<Products onSignedOut={() => undefined} />);
    expect(await screen.findByText(/Не удалось загрузить товары/)).toBeTruthy();
    expect(screen.getByText("Импорт ещё не запускался")).toBeTruthy();
  });

  it("сеть упала при загрузке списка — сообщение, а не вечная загрузка", async () => {
    mockApi({
      "GET /v1/products": { status: 0 },
      "GET /v1/sync/runs": { status: 200, body: { items: [run("done")] } },
    });
    render(<Products onSignedOut={() => undefined} />);
    expect(await screen.findByText(/Не удалось загрузить товары/)).toBeTruthy();
  });

  it("клик по карточке открывает товар, «← Все товары» возвращает к списку без перезагрузки", async () => {
    const d = productDetail();
    mockApi({
      "GET /v1/products": { status: 200, body: { items: [product(101, { id: d.id })], total: 1 } },
      [`GET /v1/products/${d.id}`]: { status: 200, body: d },
      "GET /v1/sync/runs": { status: 200, body: { items: [run("done")] } },
    });
    render(<Products onSignedOut={() => undefined} />);
    fireEvent.click(await screen.findByText("Товар 101"));
    expect(window.location.pathname).toBe(`/products/${d.id}`);
    expect(await screen.findByRole("heading", { name: "Куртка зимняя" })).toBeTruthy();
    expect(screen.getByText("Товар 101").closest("[hidden]")).toBeTruthy(); // список скрыт, но смонтирован

    fireEvent.click(screen.getByText("← Все товары"));
    expect(window.location.pathname).toBe("/");
    expect(screen.getByText("Товар 101").closest("[hidden]")).toBeNull();
    expect(productCalls()).toHaveLength(1);

    window.history.back(); // кнопка «Назад» браузера — событие popstate
    await vi.waitFor(() => expect(screen.getByText("Товар 101").closest("[hidden]")).toBeTruthy());
    expect(window.location.pathname).toBe(`/products/${d.id}`);
  });

  it("прямая ссылка на товар открывает его сразу", async () => {
    const d = productDetail();
    window.history.replaceState(null, "", `/products/${d.id}`);
    mockApi({
      "GET /v1/products": { status: 200, body: { items: [], total: 0 } },
      [`GET /v1/products/${d.id}`]: { status: 200, body: d },
      "GET /v1/sync/runs": { status: 200, body: { items: [run("done")] } },
    });
    render(<Products onSignedOut={() => undefined} />);
    expect(await screen.findByRole("heading", { name: "Куртка зимняя" })).toBeTruthy();
  });

  it("401 на списке — выход из кабинета", async () => {
    mockApi({
      "GET /v1/products": { status: 401, body: { title: "Войдите по токену WB", status: 401 } },
      "GET /v1/sync/runs": { status: 401, body: { title: "Войдите по токену WB", status: 401 } },
    });
    const onSignedOut = vi.fn();
    render(<Products onSignedOut={onSignedOut} />);
    await vi.waitFor(() => expect(onSignedOut).toHaveBeenCalled());
  });

  it("переключатель «На витрине»: сразу на экране, PATCH с visible, повтор — обратно", async () => {
    listApi({ [`PATCH /v1/products/${product(2).id}`]: (req) => ({ status: 200, body: productDetail({ id: product(2).id, visible: (req.body as { visible: boolean }).visible }) }) });
    render(<Products onSignedOut={() => undefined} />);
    await screen.findByText("Товар 2");
    fireEvent.click(sw("Товар 2"));
    expect(isOn(sw("Товар 2"))).toBe(true); // не ждёт ответа
    await vi.waitFor(() => expect(calls[calls.length - 1]?.body).toEqual({ visible: true }));
    fireEvent.click(sw("Товар 2"));
    await vi.waitFor(() => expect(calls[calls.length - 1]?.body).toEqual({ visible: false }));
    expect(isOn(sw("Товар 2"))).toBe(false);
  });

  it("ошибка при переключении — отметка возвращается и виден текст; 401 — выход", async () => {
    const onSignedOut = vi.fn();
    listApi({
      [`PATCH /v1/products/${product(1).id}`]: { status: 422, body: { title: "Товар в архиве", status: 422, detail: "Карточки больше нет на WB" } },
      [`PATCH /v1/products/${product(2).id}`]: { status: 401, body: { title: "unauthorized", status: 401 } },
    });
    render(<Products onSignedOut={onSignedOut} />);
    await screen.findByText("Товар 2");
    fireEvent.click(sw("Товар 1"));
    expect(isOn(sw("Товар 1"))).toBe(false);
    expect(await screen.findByText("Карточки больше нет на WB")).toBeTruthy();
    expect(isOn(sw("Товар 1"))).toBe(true);

    fireEvent.click(sw("Товар 2"));
    await vi.waitFor(() => expect(onSignedOut).toHaveBeenCalledTimes(1));
    expect(isOn(sw("Товар 2"))).toBe(false);
  });

  it("«Показать все» — все, кроме архивных, и число изменённых; «Скрыть все» при сбое сети — откат", async () => {
    let down = false;
    listApi({ "POST /v1/products/bulk": () => (down ? { status: 0 } : { status: 200, body: { changed: 1 } }) });
    render(<Products onSignedOut={() => undefined} />);
    await screen.findByText("Товар 2");
    fireEvent.click(screen.getByRole("button", { name: "Показать все" }));
    expect([isOn(sw("Товар 2")), isOn(sw("Товар 1")), isOn(sw("Товар 3"))]).toEqual([true, true, false]);
    expect(await screen.findByText("Показано товаров: 1")).toBeTruthy();
    expect(calls[calls.length - 1]?.body).toEqual({ all: true, visible: true });

    down = true;
    fireEvent.click(screen.getByRole("button", { name: "Скрыть все" }));
    expect(isOn(sw("Товар 2"))).toBe(false);
    expect(await screen.findByText("Не удалось сохранить. Попробуйте ещё раз.")).toBeTruthy();
    expect([isOn(sw("Товар 2")), isOn(sw("Товар 1"))]).toEqual([true, true]);
  });

  it("переключатель на экране товара обновляет и список", async () => {
    const d = productDetail({ id: product(2).id, nmId: 2, title: "Товар 2", visible: false });
    window.history.replaceState(null, "", `/products/${d.id}`);
    listApi({
      [`GET /v1/products/${d.id}`]: { status: 200, body: d },
      [`PATCH /v1/products/${d.id}`]: { status: 200, body: { ...d, visible: true } },
    });
    render(<Products onSignedOut={() => undefined} />);
    await screen.findByRole("heading", { name: "Товар 2" });
    fireEvent.click(screen.getAllByRole("switch", { name: "На витрине: Товар 2" })[0]);
    fireEvent.click(await screen.findByText("← Все товары"));
    await vi.waitFor(() => expect(isOn(sw("Товар 2"))).toBe(true));
  });

  it("«/» переводит фокус в поиск", async () => {
    listApi();
    render(<Products onSignedOut={() => undefined} />);
    await screen.findByText("Товар 2");
    fireEvent.keyDown(window, { code: "Slash" });
    expect(document.activeElement).toBe(screen.getByLabelText("Поиск товаров"));
  });

  describe("выбор нескольких товаров", () => {
    const pick = (title: string, shiftKey = false) => fireEvent.click(screen.getByRole("checkbox", { name: `Выбрать: ${title}` }), { shiftKey });
    const picked = () => screen.getAllByRole("checkbox", { checked: true }).map((c) => c.getAttribute("aria-label"));
    const bulk = () => calls.filter((c) => c.path === "/v1/products/bulk");

    it("флажок выбирает, Shift — отрезок, вместо счётчика — «Выбрано N» и действия; «Снять выбор»", async () => {
      listApi();
      render(<Products onSignedOut={() => undefined} />);
      await screen.findByText("Товар 2");
      expect(screen.queryByRole("button", { name: "Показать выбранные" })).toBeNull();
      pick("Товар 2");
      expect(screen.getByText("Выбрано 1")).toBeTruthy();
      pick("Товар 3", true); // Товар 2 … Товар 3 — все три по порядку списка
      expect(picked()).toEqual(["Выбрать: Товар 2", "Выбрать: Товар 1", "Выбрать: Товар 3"]);
      pick("Товар 1", true); // по отмеченному — снимает отрезок от прошлого
      expect(picked()).toEqual(["Выбрать: Товар 2"]);
      expect(screen.getByRole("checkbox", { name: "Выбрать: Товар 2" }).closest(".card.selected")).toBeTruthy();
      fireEvent.click(screen.getByRole("button", { name: "Снять выбор" }));
      expect(screen.queryAllByRole("checkbox", { checked: true })).toHaveLength(0);
      expect(screen.getByText("Показано 3 из 3")).toBeTruthy();
    });

    it("«Показать выбранные» — сразу на экране и POST с ids; «Скрыть выбранные» при ошибке — откат и текст", async () => {
      let fail = false;
      listApi({ "POST /v1/products/bulk": () => (fail ? { status: 400, body: { title: "Нужно ids или all", status: 400 } } : { status: 200, body: { changed: 1 } }) });
      render(<Products onSignedOut={() => undefined} />);
      await screen.findByText("Товар 2");
      pick("Товар 2");
      pick("Товар 3", true);
      fireEvent.click(screen.getByRole("button", { name: "Показать выбранные" }));
      expect([isOn(sw("Товар 2")), isOn(sw("Товар 1")), isOn(sw("Товар 3"))]).toEqual([true, true, false]); // архивный не показать
      expect(await screen.findByText("Показано товаров: 1")).toBeTruthy();
      expect(bulk()[0].body).toEqual({ ids: [product(2).id, product(1).id, product(3).id], visible: true });

      fail = true;
      fireEvent.click(screen.getByRole("button", { name: "Скрыть выбранные" }));
      expect(isOn(sw("Товар 2"))).toBe(false);
      expect(await screen.findByText("Нужно ids или all")).toBeTruthy();
      expect([isOn(sw("Товар 2")), isOn(sw("Товар 1"))]).toEqual([true, true]);
      expect(screen.getByText("Выбрано 3")).toBeTruthy(); // выбор остаётся — можно повторить
    });

    it("401 на действии с выбранными — откат и выход; новый поиск сбрасывает выбор", async () => {
      const onSignedOut = vi.fn();
      listApi({ "POST /v1/products/bulk": { status: 401, body: { title: "unauthorized", status: 401 } } });
      render(<Products onSignedOut={onSignedOut} />);
      await screen.findByText("Товар 2");
      pick("Товар 2");
      fireEvent.click(screen.getByRole("button", { name: "Показать выбранные" }));
      await vi.waitFor(() => expect(onSignedOut).toHaveBeenCalledTimes(1));
      expect(isOn(sw("Товар 2"))).toBe(false);

      fireEvent.click(screen.getByRole("button", { name: "Найти" }));
      await vi.waitFor(() => expect(screen.queryByText("Выбрано 1")).toBeNull());
    });
  });
});
