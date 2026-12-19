import { Fragment, type CSSProperties, type ReactNode } from "react";
import s from "./page.module.css"; // первым: стили блоков идут после стилей страницы
import { Banner } from "./banner";
import { ProductDescription } from "./description";
import { Features } from "./features";
import { Footer } from "./footer";
import { ProductGallery } from "./gallery";
import { ProductGrid } from "./grid";
import { Header } from "./header";
import { ProductInfo } from "./info";
import { bool, cx, list, paragraphs, str } from "./props";
import { Reviews } from "./reviews";
import { ProductSpecs } from "./specs";
import { Text } from "./text";
import type { Block, BlockProps, Ctx, Theme } from "./types";

// Блоки витрины — единственная реализация: её же рисует холст конструктора (web/admin/blocks —
// ссылка на эту папку). Поэтому здесь нет ни Next, ни кабинета: только React и CSS-модули.

type Spec = {
  v: number; // версия, которую поддерживает витрина
  render: (p: BlockProps) => ReactNode;
  empty?: (b: Block) => boolean; // показывать нечего — покупатель блока не увидит
};

const noItems = (b: Block) => list(b.data, "items").length === 0;

export const registry: Record<string, Spec> = {
  header: { v: 1, render: Header },
  banner: { v: 1, render: Banner, empty: (b) => !str(b.props, "heading") },
  text: { v: 1, render: Text, empty: (b) => !str(b.props, "heading") && paragraphs(str(b.props, "body")).length === 0 },
  features: { v: 1, render: Features, empty: (b) => list(b.props, "items").length === 0 },
  product_grid: { v: 1, render: ProductGrid, empty: noItems },
  product_gallery: { v: 1, render: ProductGallery },
  product_info: { v: 1, render: ProductInfo },
  product_description: { v: 1, render: ProductDescription, empty: (b) => paragraphs(str(b.data, "text")).length === 0 },
  product_specs: { v: 1, render: ProductSpecs, empty: noItems },
  reviews: { v: 1, render: Reviews, empty: noItems },
  footer: { v: 1, render: Footer },
};

/** Блоки, которые витрина умеет рисовать: незнакомый тип или версия новее — пропускаются. */
export const supported = (blocks: Block[]) => blocks.filter((b) => registry[b.type] && b.v <= registry[b.type].v);

const WITH_PHOTOS = ["product_gallery", "product_grid"];
/** Рядом с фото при layout=side: название с кнопкой и описание — в колонке справа. */
const ASIDE = ["product_info", "product_description"];

/** Обёртка блока: attrs — место и отступы на странице; content — null, если показывать нечего. */
export type Frame = (block: Block, attrs: { id: string; className: string }, content: ReactNode) => ReactNode;

const plain: Frame = (_, attrs, content) => <div {...attrs}>{content}</div>;

/**
 * Страница витрины по документу; первая картинка страницы грузится с высоким приоритетом.
 * Конструктор передаёт frame — свою обёртку с выделением и кнопками; вид самих блоков она не меняет.
 */
export function Page({ blocks: all, theme, base, frame }: { blocks: Block[]; theme: Theme; base: string; frame?: Frame }) {
  const blocks = supported(all);
  const ctx: Ctx = { base, priorityBlock: frame ? undefined : blocks.find((b) => WITH_PHOTOS.includes(b.type))?.id };
  const one = (b: Block) => {
    const { render: Render, empty } = registry[b.type];
    const sticky = b.type === "header" && bool(b.props, "sticky", true);
    const attrs = { id: b.id, className: cx(s.block, sticky && s.sticky) };
    return <Fragment key={b.id}>{(frame ?? plain)(b, attrs, empty?.(b) ? null : <Render block={b} ctx={ctx} />)}</Fragment>;
  };
  // Галерея «слева»: фото и колонка справа (название, кнопка, описание); по умолчанию лента сверху, всё — под ней.
  const side = blocks.find((b) => b.type === "product_gallery" && b.props.layout === "side");
  const aside = side ? blocks.filter((b) => ASIDE.includes(b.type)) : [];
  return (
    <div className={s.root}>
      <div className={s.page} style={typeof theme.accent === "string" ? ({ "--accent-shop": theme.accent } as CSSProperties) : undefined}>
        {blocks.map((b) =>
          b === side ? (
            <div key={b.id} className={s.side}>
              {one(b)}
              {aside.length > 0 && <div>{aside.map(one)}</div>}
            </div>
          ) : aside.includes(b) ? null : (
            one(b)
          ),
        )}
      </div>
    </div>
  );
}
