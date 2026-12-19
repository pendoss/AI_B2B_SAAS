import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { golden } from "../../../lib/golden";

// Кэш Next без сервера — просто вызов: здесь проверяются страницы, кэш — в lib/api.test.ts.
vi.mock("next/cache", () => ({ unstable_cache: (fn: () => unknown) => fn }));
import Storefront, { generateMetadata } from "./page";
import ProductPage, { generateMetadata as productMetadata } from "./p/[product]/page";
import Unavailable from "./not-found";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

// Опубликованная витрина sever: манифест и документ товара 101; остальное — 404.
function api() {
  const manifest = { schema: "wbsite.site/1", shop: { slug: "sever", title: "Север" }, theme: {}, catalog: golden("catalog"), products: [] };
  vi.stubGlobal("fetch", async (url: string) => {
    const body = url.endsWith("/sites/sever") ? manifest : url.endsWith("/sites/sever/products/101") ? golden("product") : undefined;
    return new Response(body ? JSON.stringify(body) : null, { status: body ? 200 : 404 });
  });
}

const params = <T,>(p: T) => ({ params: Promise.resolve(p) });

describe("страницы витрины", () => {
  it("главная опубликованной витрины и её метаданные", async () => {
    api();
    render(await Storefront(params({ slug: "sever" })));
    expect(screen.getByRole("heading", { name: "Зима" })).toBeTruthy();
    expect((await generateMetadata(params({ slug: "sever" }))).title).toBe("Север — одежда");
  });

  it("неизвестный, снятый или неверный адрес — «Витрина недоступна»", async () => {
    api();
    await expect(Storefront(params({ slug: "gone" }))).rejects.toThrow("NEXT_HTTP_ERROR_FALLBACK;404");
    await expect(Storefront(params({ slug: "Bad Slug" }))).rejects.toThrow("NEXT_HTTP_ERROR_FALLBACK;404");
    expect((await generateMetadata(params({ slug: "gone" }))).title).toBe("Витрина недоступна");
    render(<Unavailable />);
    expect(screen.getByRole("heading", { name: "Витрина недоступна" })).toBeTruthy();
  });

  it("страница товара по <nmId>-<название>; нет товара или неверный адрес — 404", async () => {
    api();
    render(await ProductPage(params({ slug: "sever", product: "101-lyuboe-nazvanie" })));
    expect(screen.getByRole("heading", { level: 1, name: "Куртка зимняя" })).toBeTruthy();
    expect((await productMetadata(params({ slug: "sever", product: "101" }))).title).toBe("Куртка зимняя — Север");
    await expect(ProductPage(params({ slug: "sever", product: "103-sharf" }))).rejects.toThrow("NEXT_HTTP_ERROR_FALLBACK;404");
    await expect(ProductPage(params({ slug: "sever", product: "sharf" }))).rejects.toThrow("NEXT_HTTP_ERROR_FALLBACK;404");
    expect((await productMetadata(params({ slug: "sever", product: "103" }))).title).toBe("Витрина недоступна");
  });
});
