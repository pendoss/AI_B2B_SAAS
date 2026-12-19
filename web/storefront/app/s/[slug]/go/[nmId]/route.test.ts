import { afterEach, describe, expect, it, vi } from "vitest";
import { GET } from "./route";

afterEach(() => vi.restoreAllMocks());

const go = (slug: string, nmId: string, query = "") =>
  GET(new Request(`http://localhost/s/${slug}/go/${nmId}${query}`), { params: Promise.resolve({ slug, nmId }) });

describe("«Купить на WB»", () => {
  it("302 на карточку WB с UTM, клик — в лог с блоком", async () => {
    const log = vi.spyOn(console, "log").mockImplementation(() => undefined);
    const res = await go("sever", "101", "?b=info");
    expect(res.status).toBe(302);
    expect(res.headers.get("Location")).toBe("https://www.wildberries.ru/catalog/101/detail.aspx?utm_source=wbsite&utm_medium=storefront&utm_campaign=sever");
    expect(JSON.parse(log.mock.calls[0][0] as string)).toEqual({ msg: "buy_click", slug: "sever", nmId: 101, blockId: "info" });
  });

  it("демо-магазин — на главную WB: его товаров на WB нет", async () => {
    vi.spyOn(console, "log").mockImplementation(() => undefined);
    const res = await go("demo", "9000000101", "?b=info");
    expect(res.headers.get("Location")).toBe("https://www.wildberries.ru/?utm_source=wbsite&utm_medium=storefront&utm_campaign=demo");
  });

  it("nmId не цифры или неверный адрес — 404; мусор в b не попадает в лог", async () => {
    const log = vi.spyOn(console, "log").mockImplementation(() => undefined);
    for (const [slug, nm] of [["sever", "101abc"], ["sever", "https:evil.com"], ["Sever", "1"]]) {
      expect((await go(slug, nm)).status).toBe(404);
    }
    expect(log).not.toHaveBeenCalled();
    await go("sever", "5", "?b=%3Cscript%3E");
    expect(JSON.parse(log.mock.calls[0][0] as string).blockId).toBe("");
  });
});
