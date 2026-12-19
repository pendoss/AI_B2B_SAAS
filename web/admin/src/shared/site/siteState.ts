import type { Site, SiteVersion } from "../api/client";

// Что сейчас с витриной — для строки статуса в шапке кабинета и на экране версий.

export type SiteState =
  | { kind: "draft" | "unpublished" }
  /** stale — черновик сохранён позже текущей версии: есть неопубликованные изменения */
  | { kind: "live"; url?: string; version?: number; stale: boolean };

/** Статус витрины по ответам GET /v1/site и /v1/site/versions. */
export function siteState(site: Pick<Site, "status" | "url" | "pages">, versions: SiteVersion[]): SiteState {
  if (site.status !== "published") return { kind: site.status };
  const current = versions.find((v) => v.current);
  const edited = Math.max(...site.pages.map((p) => Date.parse(p.updatedAt)));
  return { kind: "live", url: site.url, version: current?.number, stale: !!current && edited > Date.parse(current.createdAt) };
}
