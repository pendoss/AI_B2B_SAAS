// @vitest-environment jsdom
import { describe, expect, it } from "vitest";
import { checkImage } from "./upload";

describe("checkImage", () => {
  it("тип и размер по назначению — как на сервере", () => {
    expect(checkImage("logo", { size: 1000, type: "image/png" })).toBeUndefined();
    expect(checkImage("banner", { size: 4 << 20, type: "image/webp" })).toBeUndefined();
    expect(checkImage("logo", { size: (2 << 20) + 1, type: "image/jpeg" })).toBe("Файл больше 2 МБ");
    expect(checkImage("banner", { size: (5 << 20) + 1, type: "image/jpeg" })).toBe("Файл больше 5 МБ");
    expect(checkImage("logo", { size: 10, type: "image/svg+xml" })).toBe("Нужна картинка PNG, JPEG или WebP");
    expect(checkImage("logo", { size: 10, type: "" })).toBe("Нужна картинка PNG, JPEG или WebP");
  });
});
