import s from "./grid.module.css";
import { actionHref } from "./links";
import base from "./page.module.css";
import { Photo } from "./photo";
import photo from "./photo.module.css";
import { list, num, rating, str } from "./props";
import type { BlockProps, Card } from "./types";

export function ProductGrid({ block: { id, props, data }, ctx }: BlockProps) {
  return (
    <section aria-label={str(props, "heading") || "Товары"}>
      {str(props, "heading") && <h2>{str(props, "heading")}</h2>}
      <ul className={s.grid} style={{ "--cols": num(props, "columns", 4) } as React.CSSProperties}>
        {list<Card>(data, "items").map((c, i) => (
          <li key={c.nmId}>
            <a href={actionHref(ctx, c.action)} className={s.card}>
              {/* Подпись — название товара; фото рядом декоративное, чтобы имя ссылки не повторялось. */}
              {c.image ? <Photo image={{ ...c.image, alt: "" }} priority={i === 0 && ctx.priorityBlock === id} /> : <span className={photo.none}>Нет фото</span>}
              <span className={s.title}>{c.title}</span>
              {c.rating && (
                <small className={s.rating}>
                  <span aria-hidden="true">★</span> <span className={base.srOnly}>Рейтинг </span>
                  {rating(c.rating.value)}
                </small>
              )}
            </a>
          </li>
        ))}
      </ul>
    </section>
  );
}
