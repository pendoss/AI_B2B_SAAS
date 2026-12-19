import { describe, expect, it } from "vitest";
import { archived, before, restore, withVisible } from "./visibility";

const items = [
  { id: "a", status: "active", visible: false },
  { id: "b", status: "active", visible: true },
  { id: "c", status: "archived", visible: false },
];
const marks = (list: typeof items) => list.map((p) => p.visible);

describe("visibility", () => {
  it("archived", () => {
    expect(archived(items[2])).toBe(true);
    expect(archived(items[0])).toBe(false);
  });

  it("withVisible: все или по id; архивный не показывается, но скрывается; исходный список не меняется", () => {
    expect(marks(withVisible(items, true))).toEqual([true, true, false]);
    expect(marks(withVisible(items, false))).toEqual([false, false, false]);
    expect(marks(withVisible(items, true, ["a"]))).toEqual([true, true, false]);
    expect(marks(withVisible(items, true, ["c"]))).toEqual([false, true, false]);
    expect(withVisible([{ ...items[2], visible: true }], false)[0].visible).toBe(false);
    expect(marks(items)).toEqual([false, true, false]);
    expect(withVisible([], true)).toEqual([]);
  });

  it("before + restore откатывают только то, что изменила правка", () => {
    const prev = before(items, true);
    expect(prev).toEqual({ a: false, b: true }); // c архивный — не меняется
    const changed = withVisible(items, true);
    const other = withVisible(changed, false, ["b"]); // параллельная правка другого товара
    expect(marks(restore(other, { a: prev.a }))).toEqual([false, false, false]);
    expect(restore(items, {})).toEqual(items);
  });
});
