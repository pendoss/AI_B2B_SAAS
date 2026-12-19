import type { Block, Theme } from "../blocks/types";

// Контракт опубликованной витрины (wbsite.site/1, wbsite.page/1) — то, что отдаёт
// wbsite-api по /public/v1. Сами блоки и их данные — blocks/types.

export type Doc = {
  schema: string;
  page: { kind: string; path: string; title: string; seo: { title: string; description: string } };
  blocks: Block[];
};

export type Manifest = {
  schema: string;
  shop: { slug: string; title: string };
  theme: Theme;
  catalog: Doc;
  products: { nmId: number; title: string; path: string }[];
};
