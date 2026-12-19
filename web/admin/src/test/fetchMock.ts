// Подмена fetch для тестов экранов: API-клиент запоминает globalThis.fetch при создании,
// поэтому модуль импортируется в тесте первым и ставит диспетчер, а маршруты
// задаются в каждом тесте через mockApi().

export type MockResponse = { status: number; body?: unknown };
export type Route = (req: { method: string; path: string; query: URLSearchParams; body: unknown }) => MockResponse;

export type Call = { method: string; path: string; query: URLSearchParams; body: unknown };

let routes: Record<string, Route | MockResponse> = {};
export let calls: Call[] = [];

export function mockApi(r: Record<string, Route | MockResponse>) {
  routes = r;
  calls = [];
}

globalThis.fetch = async (input: RequestInfo | URL, init?: RequestInit) => {
  const req = input instanceof Request ? input : new Request(input, init);
  const url = new URL(req.url);
  const text = req.method === "GET" || req.method === "HEAD" ? "" : await req.text();
  // Локально API за префиксом прокси (config.ts) — маршруты в тестах пишутся без него.
  const path = url.pathname.replace(/^\/api\/wbsite-api(?=\/)/, "");
  const call = { method: req.method, path, query: url.searchParams, body: text ? JSON.parse(text) : undefined };
  calls.push(call);
  const route = routes[`${req.method} ${path}`];
  if (!route) return new Response(JSON.stringify({ title: "no route", status: 404 }), { status: 404 });
  const res = typeof route === "function" ? route(call) : route;
  if (res.status === 0) throw new TypeError("network down");
  const headers = { "Content-Type": res.status >= 400 ? "application/problem+json" : "application/json" };
  return new Response(res.body === undefined ? null : JSON.stringify(res.body), { status: res.status, headers });
};

export const me = {
  workspaceId: "0192f3c4-7b1e-7c2a-9d40-5e8f1a2b3c4d",
  shopName: "Север",
  token: { last4: "abcd", scopes: ["content", "feedbacks"], readOnly: true, sandbox: false, status: "active" },
  site: { slug: "sever", status: "draft" },
  sessionExpiresAt: "2100-01-01T00:00:00Z",
};

export function product(nmId: number, extra: Record<string, unknown> = {}) {
  return {
    id: `00000000-0000-7000-8000-${String(nmId).padStart(12, "0")}`,
    nmId,
    title: `Товар ${nmId}`,
    photosCount: 1,
    visible: false,
    status: "active",
    ...extra,
  };
}

export function run(status: "running" | "done" | "failed", extra: Record<string, unknown> = {}) {
  return {
    id: "0192f3c4-0000-7000-8000-000000000001",
    kind: "cards",
    status,
    startedAt: "2026-11-13T12:00:00Z",
    added: 0,
    updated: 0,
    archived: 0,
    failed: 0,
    ...extra,
  };
}

export function productDetail(extra: Record<string, unknown> = {}) {
  return {
    id: "00000000-0000-7000-8000-000000000101",
    nmId: 101,
    groupId: 1,
    title: "Куртка зимняя",
    brand: "Север",
    subject: "Куртки",
    vendorCode: "K-1",
    description: "Тёплая куртка",
    status: "active",
    visible: true,
    reviewsVisible: true,
    photos: [
      { id: "00000000-0000-7000-8000-00000000a001", url: "https://cdn/1.webp", visible: true },
      { id: "00000000-0000-7000-8000-00000000a002", url: "https://cdn/2.webp", visible: false },
    ],
    characteristics: [{ name: "Цвет", values: ["красный", "синий"] }],
    wbUrl: "https://www.wildberries.ru/catalog/101/detail.aspx",
    sourceUpdatedAt: "2026-11-12T09:00:00Z",
    updatedAt: "2026-11-13T12:00:00Z",
    ...extra,
  };
}

export const catalogPageId = "0192f3c4-0000-7000-8000-00000000c001";
export const productPageId = "0192f3c4-0000-7000-8000-00000000c002";

/** Витрина как после входа: две страницы с блоками по умолчанию. */
export function site() {
  return {
    id: "0192f3c4-0000-7000-8000-00000000c000",
    slug: "sever",
    title: "Север",
    status: "draft",
    pages: [
      {
        id: catalogPageId,
        kind: "catalog",
        path: "/",
        title: "Север",
        updatedAt: "2026-11-13T12:00:00Z",
        blocks: [
          { id: "header", type: "header", v: 1, props: { showLogo: true, sticky: true } },
          { id: "grid", type: "product_grid", v: 1, props: { source: { kind: "all_visible" }, sort: "manual", columns: 4, limit: 100, showRating: true } },
          { id: "footer", type: "footer", v: 1, props: { links: [] } },
        ],
      },
      {
        id: productPageId,
        kind: "product",
        path: "/p/:product",
        title: "Товар",
        updatedAt: "2026-11-13T12:00:00Z",
        blocks: [
          { id: "header", type: "header", v: 1, props: { showLogo: true, sticky: true } },
          { id: "gallery", type: "product_gallery", v: 1, props: { thumbs: "left", zoom: true } },
          { id: "info", type: "product_info", v: 1, props: { showBrand: true, showVendorCode: false, showRating: true } },
          { id: "footer", type: "footer", v: 1, props: { links: [] } },
        ],
      },
    ],
  };
}

/** Версия витрины для экрана версий и публикации. */
export function siteVersion(number: number, extra: Record<string, unknown> = {}) {
  return { number, createdAt: `2026-11-${String(10 + number).padStart(2, "0")}T12:00:00Z`, productsCount: 3, current: false, ...extra };
}
