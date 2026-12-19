import { describe, expect, it } from "vitest";
import { actionHref, href, imageSrc } from "./links";

const ctx = { base: "/s/sever" };

describe("ссылки в документе", () => {
  it("от корня витрины; главная — без слеша", () => {
    expect([href(ctx, "/"), href(ctx, "/p/1-x")]).toEqual(["/s/sever", "/s/sever/p/1-x"]);
  });

  it("все виды действий", () => {
    expect(actionHref(ctx, { type: "open_product", nmId: 7, path: "/p/7-kurtka" })).toBe("/s/sever/p/7-kurtka");
    expect(actionHref(ctx, { type: "open_product", nmId: 7 })).toBe("/s/sever/p/7");
    expect(actionHref(ctx, { type: "open_page", path: "/" })).toBe("/s/sever");
    expect(actionHref(ctx, { type: "buy_on_wb", nmId: 7, href: "/go/7?b=info" })).toBe("/s/sever/go/7?b=info");
    expect(actionHref(ctx, { type: "open_url", url: "https://example.com" })).toBe("https://example.com");
    expect(actionHref(ctx, { type: "scroll_to", blockId: "grid" })).toBe("#grid");
  });

  it("своя картинка — от корня витрины, полный адрес — как есть", () => {
    const src = (s: string) => imageSrc(ctx, { src: s, alt: "" });
    expect([src("/img/a.webp"), src("https://api/v1/media/a.webp")]).toEqual(["/s/sever/img/a.webp", "https://api/v1/media/a.webp"]);
  });
});
