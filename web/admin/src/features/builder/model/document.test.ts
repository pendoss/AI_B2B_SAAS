import { describe, expect, it } from "vitest";
import type { Block } from "../../../shared/api/client";
import { compareBlocks, formatJson, pageRequest } from "./document";

const header: Block = { id: "header", type: "header", v: 1, props: { showLogo: true } };
const grid: Block = { id: "grid", type: "product_grid", v: 1, props: { columns: 4 } };
const footer: Block = { id: "footer", type: "footer", v: 1, props: { text: "" } };

describe("pageRequest", () => {
  it("собирает метод, путь страницы и тело с блоками", () => {
    expect(pageRequest("p-1", [header])).toEqual({ method: "PUT", path: "/v1/site/pages/p-1", body: { blocks: [header] } });
  });

  it("пустая страница — пустой список блоков", () => {
    expect(pageRequest("p-1", []).body).toEqual({ blocks: [] });
  });
});

describe("formatJson", () => {
  it("печатает с отступом в два пробела и разбирается обратно в то же значение", () => {
    const text = formatJson({ blocks: [header] });
    expect(text).toContain('\n  "blocks": [');
    expect(JSON.parse(text)).toEqual({ blocks: [header] });
  });
});

describe("compareBlocks", () => {
  it("одинаковые списки — всё без изменений", () => {
    const c = compareBlocks([header, grid], [header, grid]);
    expect(c.equal).toBe(true);
    expect(c.rows.map((r) => r.state)).toEqual(["same", "same"]);
    expect(c.rows[1]).toEqual({ index: 1, id: "grid", type: "product_grid", state: "same" });
  });

  it("новый блок и блок с другими настройками", () => {
    const c = compareBlocks([header, grid], [header, { ...grid, props: { columns: 3 } }, footer]);
    expect(c.rows.map((r) => r.state)).toEqual(["same", "changed", "new"]);
    expect(c.equal).toBe(false);
    expect(c.reordered).toBe(false);
  });

  it("другой порядок ключей у сохранённого блока — без изменений", () => {
    const fromServer = { props: { columns: 4 }, v: 1, type: "product_grid", id: "grid" } as Block;
    const c = compareBlocks([header, fromServer], [header, grid]);
    expect(c.rows.map((r) => r.state)).toEqual(["same", "same"]);
    expect(c.equal).toBe(true);
  });

  it("удалённый блок попадает в removed", () => {
    const c = compareBlocks([header, grid, footer], [header, footer]);
    expect(c.removed.map((b) => b.id)).toEqual(["grid"]);
    expect(c.equal).toBe(false);
    expect(c.reordered).toBe(false);
  });

  it("перестановка: блоки те же, порядок другой", () => {
    const c = compareBlocks([header, grid, footer], [grid, header, footer]);
    expect(c.rows.every((r) => r.state === "same")).toBe(true);
    expect(c.reordered).toBe(true);
    expect(c.equal).toBe(false);
  });

  it("вставка в середину — не перестановка", () => {
    expect(compareBlocks([header, footer], [header, grid, footer]).reordered).toBe(false);
  });

  it("обе страницы пустые — совпадают", () => {
    expect(compareBlocks([], [])).toEqual({ rows: [], removed: [], reordered: false, equal: true });
  });
});
