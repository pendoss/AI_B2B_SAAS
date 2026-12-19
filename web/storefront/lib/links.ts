// Адреса витрины и карточек WB. Ссылки внутри документа — blocks/links.

export const SLUG = /^[a-z0-9][a-z0-9-]{1,28}[a-z0-9]$/;

export const siteBase = (slug: string) => `/s/${slug}`;

/** nmId из адреса товара «<nmId>-<название>»: значим только nmId. */
export function productNmId(param: string): number | null {
  const m = /^(\d{1,15})(?:-[a-z0-9-]*)?$/.exec(param);
  return m ? Number(m[1]) : null;
}

/** Демо-магазин (internal/demo на сервере): его товаров на WB нет. */
export const DEMO_SLUG = "demo";

/** Карточка товара на WB с метками кампании; адрес строится только здесь (нет открытого редиректа). */
export function wbUrl(nmId: number, slug: string): string {
  const q = new URLSearchParams({ utm_source: "wbsite", utm_medium: "storefront", utm_campaign: slug });
  if (slug === DEMO_SLUG) return `https://www.wildberries.ru/?${q}`; // не на чужую карточку с тем же nmId
  return `https://www.wildberries.ru/catalog/${nmId}/detail.aspx?${q}`;
}
