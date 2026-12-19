import { describe, expect, it } from "vitest";
import { createDragSource } from "./drag";

describe("createDragSource", () => {
  it("start / peek / take / clear", () => {
    const d = createDragSource();
    expect(d.peek()).toBeUndefined();
    d.start({ kind: "new", type: "text" });
    expect(d.peek()).toEqual({ kind: "new", type: "text" });
    expect(d.take()).toEqual({ kind: "new", type: "text" });
    expect(d.take()).toBeUndefined();
    d.start({ kind: "move", id: "a" });
    d.clear();
    expect(d.peek()).toBeUndefined();
  });

  it("у каждого экрана свой источник", () => {
    const a = createDragSource();
    const b = createDragSource();
    a.start({ kind: "move", id: "x" });
    expect(b.peek()).toBeUndefined();
  });
});
