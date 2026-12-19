import base from "./page.module.css";
import { cx, list, str } from "./props";
import s from "./reviews.module.css";
import type { BlockProps } from "./types";

type Review = { rating: number; text?: string; pros?: string; cons?: string; author?: string; answer?: string; date: string };

const reviewDate = new Intl.DateTimeFormat("ru-RU", { day: "numeric", month: "long", year: "numeric", timeZone: "UTC" });

/** Звёзды оценки: закрашенные и пустые, для чтения с экрана — «Оценка N из 5». */
function Stars({ rating }: { rating: number }) {
  const n = Math.max(0, Math.min(5, Math.round(rating)));
  return (
    <span className={s.stars} role="img" aria-label={`Оценка ${n} из 5`}>
      {"★".repeat(n)}
      <span aria-hidden="true">{"★".repeat(5 - n)}</span>
    </span>
  );
}

/** Отзывы, которые продавец показал: список или лента с прокруткой. */
export function Reviews({ block: { props, data } }: BlockProps) {
  const carousel = str(props, "layout", "list") === "carousel";
  return (
    <section aria-labelledby="reviews-title">
      <h2 id="reviews-title">Отзывы</h2>
      {/* tabIndex — ленту можно прокрутить с клавиатуры, как галерею (WCAG 2.1.1). */}
      <ul className={cx(s.list, carousel && s.carousel)} aria-label="Отзывы покупателей" tabIndex={carousel ? 0 : undefined}>
        {list<Review>(data, "items").map((r, i) => (
          <li key={i} className={s.review}>
            <Stars rating={r.rating} />
            {r.text && <p>{r.text}</p>}
            {r.pros && (
              <p>
                <strong>Достоинства:</strong> {r.pros}
              </p>
            )}
            {r.cons && (
              <p>
                <strong>Недостатки:</strong> {r.cons}
              </p>
            )}
            <p className={base.muted}>{[r.author, reviewDate.format(new Date(`${r.date}T00:00:00Z`))].filter(Boolean).join(" · ")}</p>
            {r.answer && (
              <div className={s.answer}>
                <strong>Ответ продавца</strong>
                <p>{r.answer}</p>
              </div>
            )}
          </li>
        ))}
      </ul>
    </section>
  );
}
