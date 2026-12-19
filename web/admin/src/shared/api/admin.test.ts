// @vitest-environment jsdom
import { afterEach, describe, expect, it, vi } from "vitest";
import { adminApi } from "./admin";
import { api } from "./client";

afterEach(() => vi.restoreAllMocks());

describe("adminApi: свои картинки", () => {
  it("uploadMedia — multipart-форма с kind и file на POST /v1/media", async () => {
    let form: FormData | undefined;
    const post = vi.spyOn(api, "POST").mockImplementation((async (_path: string, opts: { body: unknown; bodySerializer: (b: unknown) => FormData }) => {
      form = opts.bodySerializer(opts.body);
      return { data: { file: "f.png" }, response: new Response(null, { status: 201 }) };
    }) as never);
    const file = new File(["png"], "logo.png", { type: "image/png" });
    const res = await adminApi.uploadMedia("banner", file);
    expect(post.mock.calls[0][0]).toBe("/v1/media");
    expect(form?.get("kind")).toBe("banner");
    expect((form?.get("file") as File).name).toBe("logo.png");
    expect(res).toEqual({ ok: true, data: { file: "f.png" } });
  });

  it("mediaUrl — адрес превью через API", () => {
    expect(adminApi.mediaUrl("a.png")).toMatch(/\/v1\/media\/a\.png$/);
  });
});
