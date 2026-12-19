import type { Action, Ctx, Image, Link } from "./types";

// Ссылки в документе — от корня витрины; адрес витрины добавляется здесь, из контекста.
// Переход на поддомены <slug>.wbsite.larek.tech поменяет только base.

export const href = (ctx: Ctx, path: string) => ctx.base + (path === "/" ? "" : path);

/** Своя картинка продавца: от корня витрины; полный адрес (кабинет берёт её у API) — как есть. */
export const imageSrc = (ctx: Ctx, { src }: Image) => (src.startsWith("/") ? href(ctx, src) : src);

/** Куда ведёт действие; внешняя ссылка — как есть. */
export function actionHref(ctx: Ctx, a: Action): string {
  switch (a.type) {
    case "open_product":
      return href(ctx, a.path ?? `/p/${a.nmId}`);
    case "open_page":
      return href(ctx, a.path);
    case "buy_on_wb":
      return href(ctx, a.href);
    case "open_url":
      return a.url;
    case "scroll_to":
      return `#${a.blockId}`;
  }
}

/** Ссылка из документа — шапка, кнопка баннера, подвал: внешняя в новой вкладке — с noopener. */
export function LinkTo({ link, ctx, className }: { link: Link; ctx: Ctx; className?: string }) {
  const external = link.action.type === "open_url" && link.action.newTab;
  return (
    <a href={actionHref(ctx, link.action)} className={className} {...(external && { target: "_blank", rel: "noopener noreferrer" })}>
      {link.label}
    </a>
  );
}

export function Links({ links, ctx, label, className }: { links: Link[]; ctx: Ctx; label: string; className: string }) {
  if (links.length === 0) return null;
  return (
    <nav aria-label={label} className={className}>
      {links.map((l, i) => (
        <LinkTo key={i} link={l} ctx={ctx} />
      ))}
    </nav>
  );
}
