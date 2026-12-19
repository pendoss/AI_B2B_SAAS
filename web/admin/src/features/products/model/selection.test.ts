import { describe, expect, it } from "vitest";
import { noSelection, pick } from "./selection";

const order = ["a", "b", "c", "d", "e"];

describe("selection", () => {
  it("клик отмечает и снимает один товар, запоминая якорь", () => {
    const one = pick(noSelection, order, "b", false);
    expect(one).toEqual({ ids: ["b"], anchor: "b" });
    expect(pick(one, order, "b", false)).toEqual({ ids: [], anchor: "b" });
  });

  it("Shift+клик отмечает отрезок от якоря в любую сторону, без повторов", () => {
    const s = pick(pick(noSelection, order, "b", false), order, "d", true);
    expect(s).toEqual({ ids: ["b", "c", "d"], anchor: "d" });
    expect(pick({ ids: ["e"], anchor: "e" }, order, "c", true).ids).toEqual(["e", "c", "d"]);
  });

  it("Shift+клик по отмеченному снимает отрезок; без якоря — как обычный клик", () => {
    expect(pick({ ids: ["a", "b", "c", "d"], anchor: "a" }, order, "c", true).ids).toEqual(["d"]);
    expect(pick(noSelection, order, "c", true)).toEqual({ ids: ["c"], anchor: "c" });
  });
});
