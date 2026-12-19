import type { Metadata } from "next";
import type { Card, Image } from "../blocks/types";
import type { Doc } from "./types";

/** Первая картинка документа: фото галереи или первой карточки сетки — для Open Graph. */
export function firstImage(doc: Doc): Image | undefined {
  for (const b of doc.blocks) {
    const media = (b.data.media as Image[] | undefined) ?? (b.data.items as Card[] | undefined)?.map((c) => c.image);
    const img = media?.find(Boolean);
    if (img) return img;
  }
}

/** <title>, description и Open Graph — из снапшота. */
export function pageMetadata(doc: Doc, url: string): Metadata {
  const { title, description } = doc.page.seo;
  const img = firstImage(doc);
  return {
    title,
    description,
    alternates: { canonical: url },
    openGraph: { title, description, url, type: "website", locale: "ru_RU", images: img ? [{ url: img.src, alt: img.alt }] : undefined },
  };
}

export const unavailable: Metadata = { title: "Витрина недоступна", robots: { index: false } };
