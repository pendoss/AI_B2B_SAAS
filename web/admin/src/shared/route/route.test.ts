import { describe, expect, it } from "vitest";
import { parseRoute, routePath } from "./route";

describe("route", () => {
  const id = "0192f3c4-7b1e-7c2a-9d40-5e8f1a2b3c4d";

  it("путь товара ↔ маршрут", () => {
    expect(parseRoute(`/products/${id}`)).toEqual({ name: "product", id });
    expect(parseRoute(`/products/${id.toUpperCase()}/`)).toEqual({ name: "product", id });
    expect(routePath({ name: "product", id })).toBe(`/products/${id}`);
  });

  it("конструктор: главная и шаблон товара", () => {
    expect(parseRoute("/builder")).toEqual({ name: "builder", page: "catalog" });
    expect(parseRoute("/builder/product/")).toEqual({ name: "builder", page: "product" });
    expect(routePath({ name: "builder", page: "catalog" })).toBe("/builder");
    expect(routePath({ name: "builder", page: "product" })).toBe("/builder/product");
  });

  it("версии витрины", () => {
    expect(parseRoute("/versions")).toEqual({ name: "versions" });
    expect(parseRoute("/versions/")).toEqual({ name: "versions" });
    expect(routePath({ name: "versions" })).toBe("/versions");
  });

  it("всё остальное — список товаров", () => {
    for (const p of ["/", "/products", "/products/123", `/products/${id}/edit`, "/unknown", "/builder/other", "/versions/1"]) {
      expect(parseRoute(p)).toEqual({ name: "products" });
    }
    expect(routePath({ name: "products" })).toBe("/");
  });
});
