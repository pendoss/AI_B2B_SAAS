import { describe, it, expect } from "vitest";
import { apply } from "./calc";

describe("apply", () => {
  it("adds", () => expect(apply(2, "+", 3)).toBe(5));
  it("subtracts", () => expect(apply(5, "-", 3)).toBe(2));
  it("multiplies", () => expect(apply(4, "*", 3)).toBe(12));
  it("divides", () => expect(apply(9, "/", 3)).toBe(3));
  it("guards div by zero", () => expect(apply(1, "/", 0)).toBeNaN());
});
