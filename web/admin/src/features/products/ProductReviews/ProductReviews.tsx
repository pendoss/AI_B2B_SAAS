import { Badge, Button, Switch } from "@larek/ui";
import type { Product, Review } from "../../../shared/api/client";
import { useReviews } from "../model/reviews";
import { cx } from "../../../../blocks/props";
import ui from "../../../shared/ui/ui.module.css";
import s from "./ProductReviews.module.css";

const date = new Intl.DateTimeFormat("ru-RU", { day: "numeric", month: "long", year: "numeric" });

type Props = { product: Pick<Product, "id" | "reviewsVisible">; onVisible: (visible: boolean) => void; onUnauthorized: () => void };

/**
 * Отзывы товара с WB. На витрину после публикации попадают все, кроме скрытых; можно выключить
 * отзывы товара целиком. Текст отзыва не меняется, имя автора видно, только если блок так настроен.
 */
export function ProductReviews({ product, onVisible, onUnauthorized }: Props) {
  const { state, error, moderate, more, retry } = useReviews(product.id, onUnauthorized);
  return (
    <section className={s.reviews} aria-labelledby="reviews-title">
      <h2 id="reviews-title">Отзывы с Wildberries</h2>
      <label className={s.toggle}>
        <Switch checked={product.reviewsVisible} onCheckedChange={onVisible} />
        Показывать отзывы этого товара на витрине
      </label>
      {state.kind === "loading" && <p className={ui.muted}>Загружаем отзывы…</p>}
      {state.kind === "failed" && (
        <div className={ui.stack}>
          <p className={ui.error}>Не удалось загрузить отзывы.</p>
          <Button variant="outline" onClick={retry}>Попробовать ещё раз</Button>
        </div>
      )}
      {state.kind === "ready" && state.total === 0 && (
        <p className={ui.muted}>Отзывов пока нет. Wildberries отдаёт их частями, загрузка занимает до часа — когда продолжится, видно в разделе «Товары».</p>
      )}
      {state.kind === "ready" && state.total > 0 && product.reviewsVisible && (
        <>
          <p className={ui.mutedSmall}>
            Вместе с отзывами других вариантов этой карточки на WB. Всего {state.total}, скрыто {state.total - state.shown}. На витрине — сколько задано в блоке «Отзывы». Изменения увидят
            покупатели после публикации витрины.
          </p>
          <p className={ui.errorSmall} role="status">
            {error}
          </p>
          <ul className={s.list}>
            {state.items.map((r) => (
              <ReviewItem key={r.id} review={r} onModerate={(status, pinned) => void moderate(r.id, status, pinned)} />
            ))}
          </ul>
          {state.more && <Button variant="outline" onClick={more}>Показать ещё</Button>}
        </>
      )}
    </section>
  );
}

function ReviewItem({ review: r, onModerate }: { review: Review; onModerate: (status: "shown" | "hidden", pinned?: boolean) => void }) {
  return (
    <li className={cx(s.review, r.status === "hidden" && s.hidden)}>
      <div className={s.head}>
        <span className={s.stars} role="img" aria-label={`Оценка ${r.rating} из 5`}>
          {"★".repeat(r.rating)}
          <span aria-hidden="true">{"★".repeat(5 - r.rating)}</span>
        </span>
        {r.status === "hidden" && <Badge variant="secondary">Скрыт</Badge>}
        {r.pinned && <Badge variant="success">Закреплён</Badge>}
      </div>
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
      <p className={ui.mutedSmall}>{[r.author, date.format(new Date(r.createdAt))].filter(Boolean).join(" · ")}</p>
      {r.answer && (
        <p className={s.answer}>
          <strong>Ваш ответ на WB:</strong> {r.answer}
        </p>
      )}
      <div className={s.actions}>
        {r.status === "hidden" ? (
          <Button size="sm" onClick={() => onModerate("shown")}>Показать на витрине</Button>
        ) : (
          <>
            <Button size="sm" variant="outline" onClick={() => onModerate("shown", !r.pinned)}>{r.pinned ? "Открепить" : "Закрепить первым"}</Button>
            <Button size="sm" variant="outline" onClick={() => onModerate("hidden")}>Скрыть</Button>
          </>
        )}
      </div>
    </li>
  );
}
