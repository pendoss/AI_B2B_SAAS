import { describe, expect, it } from "vitest";
import type { Page, SiteVersion } from "../api/client";
import { siteState } from "./siteState";
import { site, siteVersion } from "../../test/fetchMock";

const url = "https://sever.wbsite.larek.tech";
// Страницы сохранены 13 ноября; версия N создана (10 + N) ноября.
const pages = site().pages as Page[];
const published = { status: "published" as const, url, pages };

describe("siteState", () => {
  it.each([
    ["черновик", { status: "draft" as const, pages }, [], { kind: "draft" }],
    ["снята, версии остались", { status: "unpublished" as const, pages }, [siteVersion(1)], { kind: "unpublished" }],
    ["работает, правок после публикации нет", published, [siteVersion(4, { current: true }), siteVersion(1)], { kind: "live", url, version: 4, stale: false }],
    ["работает, черновик новее текущей версии", published, [siteVersion(4), siteVersion(2, { current: true })], { kind: "live", url, version: 2, stale: true }],
    ["сохранено в ту же секунду, что опубликовано, — не новее", published, [siteVersion(3, { current: true })], { kind: "live", url, version: 3, stale: false }],
    ["опубликована, но версий нет — без номера и без «изменений»", { ...published, url: undefined }, [], { kind: "live", url: undefined, version: undefined, stale: false }],
  ])("%s", (_, s, versions, want) => {
    expect(siteState(s, versions as SiteVersion[])).toEqual(want);
  });
});
