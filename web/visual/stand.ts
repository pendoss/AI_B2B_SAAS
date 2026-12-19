import { readFileSync } from "node:fs";
import { PNG } from "pngjs";

// Стенд: эталоны testdata/pages, картинки и адреса трёх серверов.

export const API = "http://127.0.0.1:4180";
export const ADMIN = "http://127.0.0.1:4181";
export const STOREFRONT = "http://127.0.0.1:4182";

export const port = (url: string) => new URL(url).port;

export type Block = { id: string; type: string; v: number; props: Record<string, unknown>; data: Record<string, unknown> };
export type Doc = { page: { kind: "catalog" | "product"; path: string; title: string }; blocks: Block[] };

/** Все эталоны: новый файл сюда — новая страница в сравнении. */
export const names = ["catalog", "catalog-variants", "product", "product-variants", "empty", "unknown"] as const;

export const golden = (name: string): Doc => JSON.parse(readFileSync(new URL(`../../testdata/pages/${name}.json`, import.meta.url), "utf8"));

/** Цвет магазина: варианты — на светлом, чтобы видеть и тёмный текст на кнопках. */
export const theme = (name: string) => ({ accent: name.endsWith("-variants") ? "#ffd400" : "#7b2cbf" });

/** Картинка вместо фото с CDN: полосы, цвет — от имени файла, чтобы перепутанные фото было видно. */
export function picture(name: string): Buffer {
  const seed = Number(name.match(/\d+/)?.[0] ?? 0);
  const png = new PNG({ width: 300, height: 400 });
  for (let i = 0; i < png.data.length; i += 4) {
    const band = Math.floor(i / 4 / png.width / 40) % 2;
    png.data.set([(seed * 67 + 40) % 256, (seed * 131 + band * 60) % 256, 150 + band * 60, 255], i);
  }
  return PNG.sync.write(png);
}
