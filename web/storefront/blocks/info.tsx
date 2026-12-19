import s from "./info.module.css";
import { actionHref } from "./links";
import base from "./page.module.css";
import { bool, rating, str } from "./props";
import type { Action, BlockProps } from "./types";

export function ProductInfo({ block: { props, data }, ctx }: BlockProps) {
  const buy = data.buy as Action | undefined;
  const score = data.rating as { value: number; count: number } | undefined;
  const meta = [bool(props, "showBrand", true) && str(data, "brand"), bool(props, "showVendorCode", false) && str(data, "vendorCode") && `арт. ${str(data, "vendorCode")}`];
  return (
    <section>
      <h1>{str(data, "title")}</h1>
      {meta.some(Boolean) && <p className={base.muted}>{meta.filter(Boolean).join(" · ")}</p>}
      {bool(props, "showRating", true) && score && score.count > 0 && (
        <p className={s.rating}>
          <span aria-hidden="true">★</span> Рейтинг {rating(score.value)} <span className={base.muted}>· {reviewsCount(score.count)}</span>
        </p>
      )}
      {buy && (
        <a className={s.buy} href={actionHref(ctx, buy)} rel="nofollow">
          Купить на Wildberries
        </a>
      )}
    </section>
  );
}

/** «12 отзывов», «1 отзыв», «3 отзыва». */
export function reviewsCount(n: number) {
  const tens = n % 100, ones = n % 10;
  const word = tens > 10 && tens < 20 ? "отзывов" : ones === 1 ? "отзыв" : ones >= 2 && ones <= 4 ? "отзыва" : "отзывов";
  return `${n} ${word}`;
}
