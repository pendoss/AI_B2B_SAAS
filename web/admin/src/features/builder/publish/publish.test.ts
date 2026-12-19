import { describe, expect, it } from "vitest";
import { publishErrorText, publishText, savedText } from "./publish";

describe("publishText", () => {
  const hint = "Сначала сохраните изменения — публикуется сохранённый черновик";

  it("идёт публикация — «Публикуем…», даже при несохранённых правках", () => {
    expect(publishText({ phase: "running" }, true)).toBe("Публикуем…");
  });

  it("несохранённые правки — подсказка вместо итога", () => {
    expect(publishText({ phase: "idle" }, true)).toBe(hint);
    expect(publishText({ phase: "done", productsCount: 3 }, true)).toBe(hint);
    expect(publishText({ phase: "failed", text: "x" }, true)).toBe(hint);
  });

  it("итог: товаров в версии, без числа — просто «Опубликовано», ошибка — её текст", () => {
    expect(publishText({ phase: "idle" }, false)).toBe("");
    expect(publishText({ phase: "done", productsCount: 0 }, false)).toBe("Опубликовано товаров: 0");
    expect(publishText({ phase: "done" }, false)).toBe("Опубликовано");
    expect(publishText({ phase: "failed", text: "Нет связи" }, false)).toBe("Нет связи");
  });
});

describe("publishErrorText", () => {
  it("с названием страницы, если сервер её указал", () => {
    expect(publishErrorText({ page: "catalog", message: "m" })).toBe("Главная: m");
    expect(publishErrorText({ page: "product", blockId: "info", message: "m" })).toBe("Страница товара: m");
    expect(publishErrorText({ message: "Нет видимых товаров" })).toBe("Нет видимых товаров");
  });

  it("savedText: страницы по порядку с временем сохранения; незнакомый вид — как есть", () => {
    const at = "2026-12-18T11:21:00Z";
    const text = savedText([{ kind: "catalog", at }, { kind: "custom", at }]);
    expect(text.startsWith("Главная — ")).toBe(true);
    expect(text).toContain("; custom — ");
    expect(savedText([])).toBe("");
  });
});
