import { notFound } from "next/navigation";
import { Page } from "../../../../../blocks";
import { getProduct, getSite } from "../../../../../lib/api";
import { productNmId, SLUG, siteBase } from "../../../../../lib/links";
import { pageMetadata, unavailable } from "../../../../../lib/meta";

// Страница товара /s/<slug>/p/<nmId>-<название>: документ товара из опубликованной версии.
export const revalidate = 30; // литерал: Next читает его при сборке; = REVALIDATE в lib/api

type Params = { params: Promise<{ slug: string; product: string }> };

async function load(slug: string, product: string) {
  const nmId = productNmId(product);
  if (!SLUG.test(slug) || nmId === null) return null;
  const [site, doc] = await Promise.all([getSite(slug), getProduct(slug, nmId)]);
  return site && doc ? { site, doc } : null;
}

export async function generateMetadata({ params }: Params) {
  const { slug, product } = await params;
  const found = await load(slug, product);
  return found ? pageMetadata(found.doc, siteBase(slug) + found.doc.page.path) : unavailable;
}

export default async function ProductPage({ params }: Params) {
  const { slug, product } = await params;
  const found = await load(slug, product);
  if (!found) notFound();
  return <Page blocks={found.doc.blocks} theme={found.site.theme} base={siteBase(slug)} />;
}
