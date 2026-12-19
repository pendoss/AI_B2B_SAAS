// @vitest-environment jsdom
import { describe, expect, it } from "vitest";
import type { Block, Site } from "../../../shared/api/client";
import { builderReducer, initialBuilder } from "./builder";

const b = (id: string): Block => ({ id, type: "text", v: 1, props: {} });
const site = { id: "s", slug: "x", title: "x", status: "draft", pages: [{ id: "p", kind: "catalog", path: "/", title: "x", blocks: [b("a")], updatedAt: "" }] } as Site;
const ids = (s: typeof initialBuilder) => s.pages.catalog?.draft.map((x) => x.id);

describe("цвет магазина", () => {
  it("из ответа сервера, без темы — по умолчанию; смена цвета снимает ошибку", () => {
    expect(builderReducer(initialBuilder, { type: "loaded", site }).accent).toBe("#7b2cbf");
    let s = builderReducer(initialBuilder, { type: "loaded", site: { ...site, theme: { accent: "#047857" } } });
    expect(s.accent).toBe("#047857");
    s = builderReducer(s, { type: "accentFailed", text: "Нет связи" });
    expect(s.accentError).toBe("Нет связи");
    s = builderReducer(s, { type: "accent", accent: "#1f2937" });
    expect([s.accent, s.accentError]).toEqual(["#1f2937", undefined]);
  });
});

describe("отмена правок (⌘Z)", () => {
  it("шаг назад по каждой правке; ввод в одно поле подряд — один шаг; пустая история — без изменений", () => {
    let s = builderReducer(initialBuilder, { type: "loaded", site });
    expect(builderReducer(s, { type: "undo", page: "catalog" })).toBe(s);
    s = builderReducer(s, { type: "edit", page: "catalog", blocks: [b("a"), b("b")] });
    const typed = (text: string) => [b("a"), { ...b("b"), props: { body: text } }];
    for (const t of ["П", "Пр", "При"]) s = builderReducer(s, { type: "edit", page: "catalog", blocks: typed(t), clearError: { blockId: "b", field: "body" } });
    s = builderReducer(s, { type: "undo", page: "catalog" });
    expect(s.pages.catalog?.draft[1].props).toEqual({}); // весь ввод — одним шагом
    s = builderReducer(s, { type: "undo", page: "catalog" });
    expect(ids(s)).toEqual(["a"]);
    expect(s.history.catalog).toEqual([]);
  });

  it("«Отменить изменения» и загрузка очищают историю", () => {
    let s = builderReducer(builderReducer(initialBuilder, { type: "loaded", site }), { type: "edit", page: "catalog", blocks: [] });
    expect(s.history.catalog).toHaveLength(1);
    s = builderReducer(s, { type: "discard", page: "catalog" });
    expect(s.history.catalog).toEqual([]);
  });
});
