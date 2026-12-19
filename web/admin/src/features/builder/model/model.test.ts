import { describe, expect, it } from "vitest";
import type { Block } from "../../../shared/api/client";
import { addBlock, canAdd, canRemove, describeChange, insertionPoint, isDirty, moveBlock, moveTarget, newId, removeBlock, sameJson, scrollTargets, setProp } from "./model";

const b = (id: string, type: Block["type"] = "text"): Block => ({ id, type, v: 1, props: {} });
const ids = (list: Block[]) => list.map((x) => x.id);

describe("model", () => {
  it("canAdd: страница, предел на тип, предел страницы", () => {
    expect(canAdd([], "product_gallery", "catalog")).toEqual({ ok: false, reason: "Не для этой страницы" });
    expect(canAdd([b("header", "header")], "header", "catalog")).toEqual({ ok: false, reason: "Уже есть на странице" });
    expect(canAdd(Array.from({ length: 30 }, (_, i) => b(`t${i}`)), "text", "catalog").ok).toBe(false);
    expect(canAdd([b("t")], "text", "catalog")).toEqual({ ok: true });
  });

  it("scrollTargets: другие блоки страницы по названию, одинаковые — с id", () => {
    const page = [b("header", "header"), b("grid", "product_grid"), b("t1"), b("t2")];
    expect(scrollTargets(page, "header")).toEqual([
      ["grid", "К блоку: Сетка товаров"],
      ["t1", "К блоку: Текст (t1)"],
      ["t2", "К блоку: Текст (t2)"],
    ]);
    expect(scrollTargets(page, "t1").map(([id]) => id)).toEqual(["header", "grid", "t2"]);
    expect(scrollTargets([b("t1")], "t1")).toEqual([]);
  });

  it("преимущества: на главной и странице товара, две карточки по умолчанию", () => {
    expect(canAdd([], "features", "product")).toEqual({ ok: true });
    expect(addBlock([], "features", 0, "catalog").blocks[0].props).toEqual({
      heading: "Почему мы",
      items: [
        { title: "Доставка WB", text: "Привезём за 1–3 дня" },
        { title: "Возврат", text: "14 дней без вопросов" },
      ],
    });
  });

  it("canRemove: обязательный блок страницы удалить нельзя", () => {
    expect(canRemove(b("info", "product_info"), "product")).toBe(false);
    expect(canRemove(b("t"), "product")).toBe(true);
  });

  it("newId и addBlock: свободный id, значения по умолчанию, позиция", () => {
    expect(newId([b("banner")], "banner")).toBe("banner-2");
    expect(newId([], "product_grid")).toBe("product-grid");
    const { blocks, id } = addBlock([b("a"), b("c")], "banner", 1, "catalog");
    expect(ids(blocks)).toEqual(["a", "banner", "c"]);
    expect(id).toBe("banner");
    expect(blocks[1]).toEqual({ id: "banner", type: "banner", v: 1, props: { heading: "", subheading: "", height: "m" } });
    expect(addBlock([], "product_grid", 0, "product").blocks[0].props.heading).toBe("Похожие товары");
  });

  it("moveBlock: перед позицией в исходном списке", () => {
    const list = [b("a"), b("b"), b("c"), b("d")];
    expect(ids(moveBlock(list, "a", 3))).toEqual(["b", "c", "a", "d"]);
    expect(ids(moveBlock(list, "d", 0))).toEqual(["d", "a", "b", "c"]);
    expect(ids(moveBlock(list, "b", 4))).toEqual(["a", "c", "d", "b"]);
    expect(moveBlock(list, "b", 1)).toBe(list); // на своё место — без изменений
    expect(moveBlock(list, "b", 2)).toBe(list);
  });

  it("insertionPoint: после выбранного; без выбора — перед подвалом, без подвала — в конец", () => {
    const list = [b("h", "header"), b("t"), b("f", "footer")];
    expect(insertionPoint(list, "h")).toBe(1);
    expect(insertionPoint(list, "f")).toBe(3);
    expect(insertionPoint(list)).toBe(2);
    expect(insertionPoint(list, "нет такого")).toBe(2);
    expect(insertionPoint([b("h", "header"), b("t")])).toBe(2);
    expect(insertionPoint([])).toBe(0);
  });

  it("moveTarget: шаг выше или ниже через moveBlock; у края и без выбора — undefined", () => {
    const list = [b("a"), b("b"), b("c")];
    expect(moveTarget(list, "b", -1)).toBe(0);
    expect(moveTarget(list, "b", 1)).toBe(3);
    expect(ids(moveBlock(list, "b", moveTarget(list, "b", -1)!))).toEqual(["b", "a", "c"]);
    expect(ids(moveBlock(list, "b", moveTarget(list, "b", 1)!))).toEqual(["a", "c", "b"]);
    expect(moveTarget(list, "a", -1)).toBeUndefined();
    expect(moveTarget(list, "c", 1)).toBeUndefined();
    expect(moveTarget(list, undefined, 1)).toBeUndefined();
    expect(moveTarget(list, "нет такого", -1)).toBeUndefined();
  });

  it("removeBlock, setProp, isDirty", () => {
    const list = [b("a"), b("b")];
    expect(ids(removeBlock(list, "a"))).toEqual(["b"]);
    const changed = setProp(list, "b", "heading", "Привет");
    expect(changed[1].props).toEqual({ heading: "Привет" });
    expect(list[1].props).toEqual({}); // исходный список не меняется
    expect(setProp(changed, "b", "heading", undefined)[1].props).toEqual({});
    expect(isDirty(list, changed)).toBe(true);
    expect(isDirty(list, setProp(changed, "b", "heading", undefined))).toBe(false);
  });

  it("isDirty: блок, сохранённый сервером с другим порядком ключей, не считается изменённым", () => {
    const draft: Block[] = [{ id: "banner", type: "banner", v: 1, props: { heading: "", subheading: "", height: "m" } }];
    const fromServer = [{ v: 1, id: "banner", type: "banner", props: { height: "m", heading: "", subheading: "" } }] as Block[];
    expect(isDirty(fromServer, draft)).toBe(false);
    expect(isDirty(fromServer, setProp(draft, "banner", "height", "l"))).toBe(true);
  });

  it("sameJson: порядок ключей не важен, порядок в массивах и значения важны", () => {
    expect(sameJson({ a: 1, b: { c: [1, { d: 2, e: 3 }] } }, { b: { c: [1, { e: 3, d: 2 }] }, a: 1 })).toBe(true);
    expect(sameJson([1, 2], [2, 1])).toBe(false);
    expect(sameJson({ a: 1 }, { a: "1" })).toBe(false);
    expect(sameJson({ a: null }, { a: null })).toBe(true);
    expect(sameJson({ a: null }, {})).toBe(false);
    expect(sameJson({ a: undefined }, {})).toBe(true); // как в JSON: undefined не сохраняется
    expect(sameJson("x", "x")).toBe(true);
  });

  it("describeChange: добавление, удаление, новое место; правка полей и тот же порядок — пусто", () => {
    const list = [b("h", "header"), b("t"), b("f", "footer")];
    expect(describeChange(list, [...list, b("n", "banner")], "n")).toBe("«Баннер» добавлен: место 4 из 4");
    expect(describeChange(list, list.slice(1))).toBe("«Шапка» удалён");
    expect(describeChange(list, moveBlock(list, "f", 0), "f")).toBe("«Подвал»: место 1 из 3");
    expect(describeChange(list, setProp(list, "t", "heading", "x"), "t")).toBe("");
    expect(describeChange(list, list, "t")).toBe("");
    expect(describeChange(list, list)).toBe("");
  });
});
