import { notFound } from "next/navigation";
import { Page } from "../../../blocks";
import { getSite } from "../../../lib/api";
import { SLUG, siteBase } from "../../../lib/links";
import { pageMetadata, unavailable } from "../../../lib/meta";

// Главная витрины /s/<slug> — опубликованная версия из wbsite-api (ISR, без headers() и cookies()).
export const revalidate = 30; // литерал: Next читает его при сборке; = REVALIDATE в lib/api

type Params = { params: Promise<{ slug: string }> };

const load = async (slug: string) => (SLUG.test(slug) ? getSite(slug) : null);

export async function generateMetadata({ params }: Params) {
  const { slug } = await params;
  const site = await load(slug);
  return site ? pageMetadata(site.catalog, siteBase(slug)) : unavailable;
}

export default async function Storefront({ params }: Params) {
  const { slug } = await params;
  const site = await load(slug);
  if (!site) notFound();
  return <Page blocks={site.catalog.blocks} theme={site.theme} base={siteBase(slug)} />;
}
