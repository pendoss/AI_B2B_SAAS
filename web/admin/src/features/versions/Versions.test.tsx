// @vitest-environment jsdom
import { calls, mockApi, site, siteVersion, type MockResponse, type Route } from "../../test/fetchMock";
import { act, cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { Versions } from "./Versions";

beforeEach(() => window.history.replaceState(null, "", "/versions"));
afterEach(cleanup);

const url = "https://sever.wbsite.larek.tech";
const published = { ...site(), status: "published", url };
const versions = [siteVersion(2, { current: true, productsCount: 12 }), siteVersion(1)];

function api(extra: Record<string, Route | MockResponse> = {}) {
  mockApi({
    "GET /v1/site/versions": { status: 200, body: { items: versions } },
    "GET /v1/site": { status: 200, body: published },
    ...extra,
  });
}

async function open(onSignedOut: () => void = () => undefined) {
  render(<Versions active onSignedOut={onSignedOut} />);
  await screen.findByRole("heading", { name: "Версии витрины" });
}

const item = (n: number) => within(screen.getByRole("listitem", { name: `Версия ${n}` }));
const status = () => screen.getByRole("status");
const posts = () => calls.filter((c) => c.method === "POST");

describe("Versions", () => {
  it("статус витрины со ссылкой и список версий: дата, товары, текущая", async () => {
    api();
    await open();
    expect(screen.getByRole("link", { name: "Витрина работает ↗" }).getAttribute("href")).toBe(url);
    expect(screen.getByText("версия 2")).toBeTruthy();
    // страницы сохранены 13-го, текущая версия — 12-го
    expect(screen.getByRole("link", { name: "Есть неопубликованные изменения" }).getAttribute("href")).toBe("/builder");
    expect(screen.getAllByRole("listitem")).toHaveLength(2);
    expect(item(2).getByText("текущая")).toBeTruthy();
    expect(item(2).getByText(/12 ноября 2026 .* · товаров: 12/)).toBeTruthy();
    expect(item(2).queryByRole("button", { name: "Откатить на эту версию" })).toBeNull(); // текущая — откатывать некуда
    expect(item(1).queryByText("текущая")).toBeNull();
    expect(item(1).getByRole("button", { name: "Откатить на эту версию", description: "Версия 1" })).toBeTruthy();
    expect(item(1).getByRole("button", { name: "Посмотреть JSON", description: "Версия 1" })).toBeTruthy(); // кнопки разных версий различимы
    expect(screen.getByRole("button", { name: "Снять с публикации" })).toBeTruthy();
  });

  it("версий нет — подсказка, у черновика нечего снимать", async () => {
    api({ "GET /v1/site/versions": { status: 200, body: { items: [] } }, "GET /v1/site": { status: 200, body: site() } });
    await open();
    expect(screen.getByText("Версий пока нет — опубликуйте витрину в конструкторе.")).toBeTruthy();
    expect(screen.getByRole("link", { name: "Витрина ещё не опубликована" }).getAttribute("href")).toBe("/builder");
    expect(screen.queryByRole("button", { name: "Снять с публикации" })).toBeNull();
    expect(screen.queryByRole("link", { name: /Витрина работает/ })).toBeNull();
  });

  it("«Посмотреть JSON» — манифест версии, «Закрыть» убирает; сбой — ошибка", async () => {
    const manifest = { schema: "wbsite.site/1", shop: { slug: "sever" }, theme: {} };
    api({
      "GET /v1/site/versions/1": { status: 200, body: { ...versions[1], manifest } },
      "GET /v1/site/versions/2": { status: 500, body: { title: "x", status: 500 } },
    });
    await open();
    const button = item(1).getByRole("button", { name: "Посмотреть JSON" });
    fireEvent.click(button);
    expect(item(1).getByText("Загружаем версию 1…")).toBeTruthy();
    const json = await screen.findByLabelText("Манифест версии 1");
    expect(json.querySelector("pre")?.textContent).toBe(JSON.stringify(manifest, null, 2));
    expect(button.getAttribute("aria-expanded")).toBe("true");

    fireEvent.click(item(1).getByRole("button", { name: "Закрыть" }));
    expect(screen.queryByLabelText("Манифест версии 1")).toBeNull();
    expect(button.getAttribute("aria-expanded")).toBe("false");

    fireEvent.click(item(2).getByRole("button", { name: "Посмотреть JSON" }));
    expect(await screen.findByText("Не удалось загрузить версию 2.")).toBeTruthy();
  });

  it("ответ по версии, которую уже закрыли или сменили, не показывается", async () => {
    api({
      "GET /v1/site/versions/1": { status: 200, body: { ...versions[1], manifest: { v: 1 } } },
      "GET /v1/site/versions/2": { status: 200, body: { ...versions[0], manifest: { v: 2 } } },
    });
    await open();
    fireEvent.click(item(1).getByRole("button", { name: "Посмотреть JSON" }));
    fireEvent.click(item(2).getByRole("button", { name: "Посмотреть JSON" }));
    expect(await screen.findByLabelText("Манифест версии 2")).toBeTruthy();
    expect(screen.queryByLabelText("Манифест версии 1")).toBeNull();

    fireEvent.click(item(1).getByRole("button", { name: "Посмотреть JSON" }));
    fireEvent.click(item(1).getByRole("button", { name: "Закрыть" }));
    await act(async () => new Promise((r) => setTimeout(r, 10)));
    expect(screen.queryByRole("code")).toBeNull();
    expect(screen.queryByLabelText(/Манифест версии/)).toBeNull();
  });

  it("откат: подтверждение на месте, «Отмена» ничего не отправляет; «Да» — откат и свежий список", async () => {
    let restored = false;
    api({
      "POST /v1/site/versions/1/restore": () => ((restored = true), { status: 200, body: { slug: "sever", status: "published", url } }),
      "GET /v1/site/versions": () => ({
        status: 200,
        body: { items: [siteVersion(2, { current: !restored }), siteVersion(1, { current: restored })] },
      }),
    });
    await open();
    fireEvent.click(item(1).getByRole("button", { name: "Откатить на эту версию" }));
    expect(screen.getByRole("group", { name: "Откатить витрину на версию 1?" })).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Отмена" }));
    expect(screen.queryByRole("group")).toBeNull();
    expect(posts()).toHaveLength(0);

    fireEvent.click(item(1).getByRole("button", { name: "Откатить на эту версию" }));
    await act(async () => fireEvent.click(screen.getByRole("button", { name: "Да" })));
    expect(await screen.findByText("Витрина показывает версию 1")).toBeTruthy();
    expect(posts().map((c) => c.path)).toEqual(["/v1/site/versions/1/restore"]);
    expect(item(1).getByText("текущая")).toBeTruthy();
    expect(item(2).getByRole("button", { name: "Откатить на эту версию" })).toBeTruthy();
  });

  it("откат не удался — текст сервера, список прежний", async () => {
    api({ "POST /v1/site/versions/1/restore": { status: 404, body: { title: "Версия не найдена", status: 404 } } });
    await open();
    fireEvent.click(item(1).getByRole("button", { name: "Откатить на эту версию" }));
    await act(async () => fireEvent.click(screen.getByRole("button", { name: "Да" })));
    expect(status().textContent).toBe("Версия не найдена");
    expect(status().className).toContain("error");
    expect(item(2).getByText("текущая")).toBeTruthy();
  });

  it("снять с публикации: подтверждение, затем статус «снята» и кнопки больше нет", async () => {
    let off = false;
    api({
      "POST /v1/site/unpublish": () => ((off = true), { status: 200, body: { slug: "sever", status: "unpublished" } }),
      "GET /v1/site": () => ({ status: 200, body: off ? { ...site(), status: "unpublished" } : published }),
    });
    await open();
    fireEvent.click(screen.getByRole("button", { name: "Снять с публикации" }));
    await act(async () => fireEvent.click(within(screen.getByRole("group", { name: "Снять витрину с публикации?" })).getByRole("button", { name: "Да" })));
    await vi.waitFor(() => expect(screen.getAllByText("Витрина снята с публикации")).toHaveLength(2)); // статус витрины и итог действия
    expect(status().textContent).toBe("Витрина снята с публикации");
    expect(screen.queryByRole("button", { name: "Снять с публикации" })).toBeNull();
    expect(screen.queryByRole("link")).toBeNull();
  });

  it("сеть упала при снятии — общий текст ошибки", async () => {
    api({ "POST /v1/site/unpublish": { status: 0 } });
    await open();
    fireEvent.click(screen.getByRole("button", { name: "Снять с публикации" }));
    await act(async () => fireEvent.click(screen.getByRole("button", { name: "Да" })));
    expect(status().textContent).toBe("Не удалось изменить витрину. Попробуйте ещё раз.");
  });

  it("401 — выход: при загрузке, при просмотре версии и при откате", async () => {
    let out = 0;
    api({ "GET /v1/site": { status: 401, body: { title: "unauthorized", status: 401 } } });
    render(<Versions active onSignedOut={() => out++} />);
    await act(async () => new Promise((r) => setTimeout(r, 10)));
    expect(out).toBe(1);
    cleanup();

    const unauthorized = { status: 401, body: { title: "unauthorized", status: 401 } };
    api({ "GET /v1/site/versions/1": unauthorized, "POST /v1/site/versions/1/restore": unauthorized });
    await open(() => out++);
    await act(async () => fireEvent.click(item(1).getByRole("button", { name: "Посмотреть JSON" })));
    expect(out).toBe(2);
    fireEvent.click(item(1).getByRole("button", { name: "Откатить на эту версию" }));
    await act(async () => fireEvent.click(screen.getByRole("button", { name: "Да" })));
    expect(out).toBe(3);
  });

  it("сбой загрузки — ошибка и повтор", async () => {
    let up = false;
    api({ "GET /v1/site/versions": () => (up ? { status: 200, body: { items: versions } } : { status: 500, body: { title: "x", status: 500 } }) });
    render(<Versions active onSignedOut={() => undefined} />);
    expect(screen.getByText("Загружаем версии витрины…")).toBeTruthy();
    expect(await screen.findByText("Не удалось загрузить версии витрины.")).toBeTruthy();
    up = true;
    fireEvent.click(screen.getByRole("button", { name: "Попробовать ещё раз" }));
    expect(screen.getByText("Загружаем версии витрины…")).toBeTruthy();
    expect(await screen.findByRole("listitem", { name: "Версия 2" })).toBeTruthy();
  });

  it("скрытый раздел не грузит; каждое открытие — свежий список", async () => {
    api();
    const { rerender } = render(<Versions active={false} onSignedOut={() => undefined} />);
    await act(async () => new Promise((r) => setTimeout(r, 10)));
    expect(calls).toHaveLength(0);
    rerender(<Versions active onSignedOut={() => undefined} />);
    await screen.findByRole("heading", { name: "Версии витрины" });
    rerender(<Versions active={false} onSignedOut={() => undefined} />);
    rerender(<Versions active onSignedOut={() => undefined} />);
    await act(async () => new Promise((r) => setTimeout(r, 10)));
    expect(calls.filter((c) => c.path === "/v1/site/versions")).toHaveLength(2);
  });

  it("при возврате — прежний список сразу, без «Загружаем»; сбой тихого обновления список не убирает", async () => {
    api();
    const { rerender } = render(<Versions active onSignedOut={() => undefined} />);
    await screen.findByRole("listitem", { name: "Версия 2" });
    rerender(<Versions active={false} onSignedOut={() => undefined} />);
    api({ "GET /v1/site/versions": { status: 500, body: { title: "x", status: 500 } } });
    rerender(<Versions active onSignedOut={() => undefined} />);
    expect(screen.queryByText("Загружаем версии витрины…")).toBeNull();
    await act(async () => new Promise((r) => setTimeout(r, 10)));
    expect(calls.map((c) => c.path)).toEqual(["/v1/site/versions"]);
    expect(screen.getByRole("listitem", { name: "Версия 2" })).toBeTruthy();
    expect(screen.queryByText("Не удалось загрузить версии витрины.")).toBeNull();
  });
});
