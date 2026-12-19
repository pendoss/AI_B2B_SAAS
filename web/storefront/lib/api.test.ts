import { afterEach, describe, expect, it, vi } from "vitest";

// unstable_cache без сервера Next — проверяем, с каким ключом, тегом и сроком он вызван.
const cacheCalls: { keys: string[]; opts: { tags: string[]; revalidate: number } }[] = [];
vi.mock("next/cache", () => ({
  unstable_cache: (fn: () => unknown, keys: string[], opts: { tags: string[]; revalidate: number }) => {
    cacheCalls.push({ keys, opts });
    return fn;
  },
}));

const { getProduct, getSite, load } = await import("./api");

afterEach(() => {
  vi.unstubAllGlobals();
  vi.unstubAllEnvs();
  cacheCalls.length = 0;
});

const respond = (status: number, body?: unknown) => {
  const fetch = vi.fn(async () => new Response(body === undefined ? null : JSON.stringify(body), { status }));
  vi.stubGlobal("fetch", fetch);
  return fetch;
};

describe("данные витрины из wbsite-api", () => {
  it("манифест: адрес API без кэша fetch; кэш результата с тегом site:<slug> на 30 секунд", async () => {
    const fetch = respond(200, { schema: "wbsite.site/1" });
    expect(await getSite("sever")).toEqual({ schema: "wbsite.site/1" });
    expect(fetch).toHaveBeenCalledWith("http://localhost:8080/public/v1/sites/sever", { cache: "no-store" });
    expect(cacheCalls).toEqual([{ keys: ["public", "sever", ""], opts: { tags: ["site:sever"], revalidate: 30 } }]);
  });

  it("товар — свой ключ кэша; 404 — null (кэшируется и «нет»); другая ошибка — исключение", async () => {
    const fetch = respond(200, { schema: "wbsite.page/1" });
    await getProduct("sever", 101);
    expect((fetch.mock.calls[0] as unknown[])[0]).toBe("http://localhost:8080/public/v1/sites/sever/products/101");
    expect(cacheCalls[0].keys).toEqual(["public", "sever", "/products/101"]);
    respond(404);
    expect(await load("sever", "")).toBeNull();
    respond(500);
    await expect(load("sever", "")).rejects.toThrow("wbsite-api 500");
  });

  it("адрес API в кластере — из SVC_WBSITE_API_URL", async () => {
    vi.stubEnv("SVC_WBSITE_API_URL", "http://wbsite-api.prod:8080");
    const fetch = respond(404);
    await getSite("sever");
    expect((fetch.mock.calls[0] as unknown[])[0]).toBe("http://wbsite-api.prod:8080/public/v1/sites/sever");
  });
});
