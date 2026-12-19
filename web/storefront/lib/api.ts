import { unstable_cache } from "next/cache";
import type { Doc, Manifest } from "./types";

// Витрина читает только опубликованное из wbsite-api — никогда черновик и никогда WB.
// Кэш — результат запроса, а не ответ fetch: Next кладёт в кэш fetch только ответы 200,
// и после снятия витрины (404) отдавал бы старую страницу бесконечно. Здесь кэшируется
// и «витрины нет»; тег site:<slug> — под будущий вебхук, обновление раз в REVALIDATE секунд.

export const REVALIDATE = 30;

const base = () => process.env.SVC_WBSITE_API_URL ?? "http://localhost:8080";

/** null — витрины нет, она черновик или снята (404); другие ошибки — исключение (кэш не портится). */
export async function load<T>(slug: string, path: string): Promise<T | null> {
  const res = await fetch(`${base()}/public/v1/sites/${slug}${path}`, { cache: "no-store" });
  if (res.status === 404) return null;
  if (!res.ok) throw new Error(`wbsite-api ${res.status}`);
  return (await res.json()) as T;
}

const cached = <T>(slug: string, path: string) =>
  unstable_cache(() => load<T>(slug, path), ["public", slug, path], { tags: [`site:${slug}`], revalidate: REVALIDATE })();

export const getSite = (slug: string) => cached<Manifest>(slug, "");
export const getProduct = (slug: string, nmId: number) => cached<Doc>(slug, `/products/${nmId}`);
