import { afterEach, describe, expect, it, vi } from "vitest";
import { GET } from "./route";

afterEach(() => vi.unstubAllGlobals());

const file = `${"a".repeat(64)}.png`;
const get = (slug: string, f: string) => GET(new Request("http://localhost/"), { params: Promise.resolve({ slug, file: f }) });

describe("картинки витрины", () => {
  it("проксирует из wbsite-api с вечным кэшем", async () => {
    const fetch = vi.fn(async () => new Response("PNG", { headers: { "Content-Type": "image/png" } }));
    vi.stubGlobal("fetch", fetch);
    const res = await get("sever", file);
    expect([res.status, await res.text(), res.headers.get("Content-Type"), res.headers.get("Cache-Control")]).toEqual([
      200,
      "PNG",
      "image/png",
      "public, max-age=31536000, immutable",
    ]);
    expect((fetch.mock.calls[0] as unknown[])[0]).toBe(`http://localhost:8080/public/v1/sites/sever/media/${file}`);
  });

  it("неверное имя или адрес — 404 без запроса; нет у API — 404; сбой API — 502", async () => {
    const fetch = vi.fn(async () => new Response(null, { status: 404 }));
    vi.stubGlobal("fetch", fetch);
    for (const [slug, f] of [["sever", "../secret"], ["sever", `${"a".repeat(64)}.svg`], ["Bad", file]]) {
      expect((await get(slug, f)).status).toBe(404);
    }
    expect(fetch).not.toHaveBeenCalled();
    expect((await get("sever", file)).status).toBe(404);
    vi.stubGlobal("fetch", async () => new Response(null, { status: 500 }));
    expect((await get("sever", file)).status).toBe(502);
  });
});
