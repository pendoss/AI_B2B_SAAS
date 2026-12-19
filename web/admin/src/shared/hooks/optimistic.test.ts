// @vitest-environment jsdom
import { describe, expect, it, vi } from "vitest";
import { optimistic, request } from "./optimistic";

const handlers = () => ({ unauthorized: vi.fn(), error: vi.fn() });

describe("optimistic", () => {
  it("успех — данные, без отмены", async () => {
    const undo = vi.fn();
    const on = handlers();
    expect(await optimistic(() => undo, async () => ({ ok: true as const, data: 7 }), on)).toBe(7);
    expect(undo).not.toHaveBeenCalled();
    expect(on.error).not.toHaveBeenCalled();
  });

  it("ошибка — отмена и текст из detail, затем title, затем общий", async () => {
    for (const [problem, text] of [
      [{ title: "T", detail: "D" }, "D"],
      [{ title: "T" }, "T"],
      [undefined, "Не удалось сохранить. Попробуйте ещё раз."],
    ] as const) {
      const undo = vi.fn();
      const on = handlers();
      expect(await optimistic(() => undo, async () => ({ ok: false as const, status: 422, problem }), on)).toBeUndefined();
      expect(undo).toHaveBeenCalledTimes(1);
      expect(on.error).toHaveBeenCalledWith(text);
    }
  });

  it("401 — отмена и выход; сеть упала — как ошибка сервера", async () => {
    let on = handlers();
    await optimistic(() => () => undefined, async () => ({ ok: false as const, status: 401 }), on);
    expect(on.unauthorized).toHaveBeenCalledTimes(1);
    expect(on.error).not.toHaveBeenCalled();

    on = handlers();
    const undo = vi.fn();
    await optimistic(() => undo, () => Promise.reject(new TypeError("network down")), on);
    expect(undo).toHaveBeenCalledTimes(1);
    expect(on.error).toHaveBeenCalledTimes(1);
  });
});

describe("request", () => {
  it("ошибка — текст со своим запасным и problem целиком (errors по полям)", async () => {
    const on = handlers();
    const problem = { title: "T", errors: [{ message: "m" }] };
    expect(await request(async () => ({ ok: false as const, status: 422, problem }), on, "запасной")).toBeUndefined();
    expect(on.error).toHaveBeenCalledWith("T", problem);
    await request(() => Promise.reject(new TypeError("network down")), on, "запасной");
    expect(on.error).toHaveBeenLastCalledWith("запасной", undefined);
  });
});
