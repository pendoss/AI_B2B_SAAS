// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { Block } from "../../../shared/api/client";
import type { PageState } from "../model/builder";
import { PageJson } from "./json";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const header: Block = { id: "header", type: "header", v: 1, props: { showLogo: true, sticky: true } };
const grid: Block = { id: "grid", type: "product_grid", v: 1, props: { columns: 4 } };
const banner: Block = { id: "banner", type: "banner", v: 1, props: { heading: "Осень" } };

function page(saved: Block[], draft: Block[] = saved): PageState {
  return { id: "p-1", kind: "catalog", title: "Главная", saved, draft, errors: [] };
}

const body = () => JSON.parse(screen.getByLabelText(/Тело запроса|сохранённый на сервере/).querySelector("pre")?.textContent ?? "");
const rows = () => within(screen.getByRole("table")).getAllByRole("row").slice(1).map((r) => r.textContent);

describe("PageJson", () => {
  it("показывает запрос сохранения и тело с блоками черновика", () => {
    render(<PageJson ps={page([header, grid])} onSelect={() => undefined} />);
    expect(screen.getByRole("region", { name: "JSON: Главная" })).toBeTruthy();
    expect(screen.getByText("PUT /v1/site/pages/p-1")).toBeTruthy();
    expect(body()).toEqual({ blocks: [header, grid] });
    expect(screen.getByText("Черновик совпадает с сохранённым.")).toBeTruthy();
  });

  it("таблица блоков: порядок, id, type и состояние относительно сохранённого", () => {
    render(<PageJson ps={page([header, grid], [header, banner, { ...grid, props: { columns: 3 } }])} onSelect={() => undefined} />);
    expect(rows()).toEqual(["1Шапкаheaderheaderбез изменений", "2Баннерbannerbannerновый", "3Сетка товаровgridproduct_gridизменён"]);
    expect(screen.getByText("Черновик отличается от сохранённого — новых: 1, изменённых: 1.")).toBeTruthy();
  });

  it("удалённые блоки и перестановка названы отдельно", () => {
    render(<PageJson ps={page([header, grid, banner], [grid, header])} onSelect={() => undefined} />);
    expect(screen.getByText("Удалены из черновика: Баннер (banner).")).toBeTruthy();
    expect(screen.getByText("Черновик отличается от сохранённого — удалённых: 1, порядок изменён.")).toBeTruthy();
  });

  it("переключатель показывает документ, сохранённый на сервере", () => {
    render(<PageJson ps={page([header], [header, banner])} onSelect={() => undefined} />);
    expect(body().blocks).toHaveLength(2);
    fireEvent.click(screen.getByRole("radio", { name: "Сохранено на сервере" }));
    expect(body()).toEqual({ blocks: [header] });
    expect(screen.getByRole("radio", { name: "Сохранено на сервере" }).getAttribute("aria-checked")).toBe("true");
  });

  it("клик по блоку в таблице выбирает его; выбранный отмечен", () => {
    const onSelect = vi.fn();
    render(<PageJson ps={page([header, grid])} selectedId="grid" onSelect={onSelect} />);
    fireEvent.click(screen.getByRole("button", { name: "Шапка" }));
    expect(onSelect).toHaveBeenCalledWith("header");
    expect(screen.getByRole("button", { name: "Сетка товаров" }).closest("tr")?.getAttribute("aria-current")).toBe("true");
  });

  it("пустая страница: пустой список блоков и подсказка в таблице", () => {
    render(<PageJson ps={page([])} onSelect={() => undefined} />);
    expect(body()).toEqual({ blocks: [] });
    expect(screen.getByText("В черновике нет блоков.")).toBeTruthy();
  });

  it("«Скопировать» кладёт в буфер показанный текст", async () => {
    const writeText = vi.fn().mockResolvedValue(undefined);
    vi.stubGlobal("navigator", { clipboard: { writeText } });
    render(<PageJson ps={page([header])} onSelect={() => undefined} />);
    fireEvent.click(screen.getByRole("button", { name: "Скопировать" }));
    expect(await screen.findByRole("button", { name: "Скопировано" })).toBeTruthy();
    expect(JSON.parse(writeText.mock.calls[0][0])).toEqual({ blocks: [header] });
  });
});
