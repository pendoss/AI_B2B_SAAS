import { describe, expect, it } from "vitest";
import { golden } from "./golden";
import { firstImage, pageMetadata } from "./meta";

describe("метаданные страницы", () => {
  it("title, description, canonical и Open Graph — из снапшота", () => {
    const m = pageMetadata(golden("product"), "/s/sever/p/101-kurtka-zimnyaya");
    expect([m.title, m.description]).toEqual(["Куртка зимняя — Север", "Тёплая куртка на зиму."]);
    expect(m.openGraph?.images).toEqual([{ url: "https://cdn/1.webp", alt: "Куртка зимняя" }]);
    expect(m.alternates?.canonical).toBe("/s/sever/p/101-kurtka-zimnyaya");
  });

  it("первая картинка: из сетки каталога; без картинок — нет og:image", () => {
    expect(firstImage(golden("catalog"))?.src).toBe("https://cdn/1.webp");
    expect(pageMetadata(golden("empty"), "/").openGraph?.images).toBeUndefined();
  });
});
