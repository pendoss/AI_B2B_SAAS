import { Badge, Button } from "@larek/ui";
import { useState } from "react";
import type { Product, ProductPhoto } from "../../../shared/api/client";
import { keyed } from "../../../shared/keys";
import { Photo } from "../Photo/Photo";
import { VisibilitySwitch } from "../VisibilitySwitch/VisibilitySwitch";
import { useProduct } from "../model/product";
import { ProductReviews } from "../ProductReviews/ProductReviews";
import { cx } from "../../../../blocks/props";
import ui from "../../../shared/ui/ui.module.css";
import s from "./ProductView.module.css";

type Props = { id: string; onBack: () => void; onUnauthorized: () => void; onVisible?: (id: string, visible: boolean) => void };

/** Экран товара: данные берёт из хука, разметку отдаёт ProductDetails. */
export function ProductView({ id, onBack, onUnauthorized, onVisible }: Props) {
  const { state, retry, error, setVisible, setReviewsVisible } = useProduct(id, onUnauthorized);

  return (
    <section className={s.view} aria-labelledby="product-title">
      <a
        className={ui.link}
        href="/"
        onClick={(e) => {
          e.preventDefault();
          onBack();
        }}
      >
        ← Все товары
      </a>
      {state.kind === "loading" && <p className={ui.muted}>Загружаем товар…</p>}
      {state.kind === "not-found" && (
        <p className={ui.error} id="product-title">
          Товар не найден. Возможно, он из другого магазина или ссылка устарела.
        </p>
      )}
      {state.kind === "failed" && (
        <div className={ui.stack}>
          <p className={ui.error} id="product-title">
            Не удалось загрузить товар.
          </p>
          <Button variant="outline" onClick={retry}>Попробовать ещё раз</Button>
        </div>
      )}
      {state.kind === "ready" && (
        <ProductDetails
          product={state.product}
          error={error}
          onVisible={(v) => void setVisible(v).then((p) => p && onVisible?.(p.id, p.visible))}
        />
      )}
      {state.kind === "ready" && <ProductReviews product={state.product} onVisible={(v) => void setReviewsVisible(v)} onUnauthorized={onUnauthorized} />}
    </section>
  );
}

const dateTime = new Intl.DateTimeFormat("ru-RU", { dateStyle: "medium", timeStyle: "short" });

type DetailsProps = { product: Product; error?: string; onVisible: (visible: boolean) => void };

/** Карточка товара целиком — только разметка. */
export function ProductDetails({ product: p, error, onVisible }: DetailsProps) {
  return (
    <div className={s.details}>
      <Gallery photos={p.photos} title={p.title} />
      <div className={s.info}>
        <h1 id="product-title">{p.title}</h1>
        <p className={ui.mutedSmall}>
          {[p.brand, p.subject, p.vendorCode && `арт. ${p.vendorCode}`, `nmID ${p.nmId}`].filter(Boolean).join(" · ")}
        </p>
        <VisibilitySwitch product={p} onChange={onVisible} />
        <p className={ui.errorSmall} role="status">
          {error}
        </p>
        <p>
          <a className={ui.link} href={p.wbUrl} target="_blank" rel="noopener noreferrer">
            Открыть на Wildberries ↗
          </a>
        </p>

        <h2>Описание</h2>
        {p.description ? <p className={s.description}>{p.description}</p> : <p className={ui.muted}>Описания нет.</p>}

        <h2>Характеристики</h2>
        {p.characteristics.length > 0 ? (
          <dl className={s.chars}>
            {keyed(p.characteristics, (c) => c.name).map(([key, c]) => (
              <div key={key}>
                <dt>{c.name}</dt>
                <dd>{c.values.join(", ")}</dd>
              </div>
            ))}
          </dl>
        ) : (
          <p className={ui.muted}>Характеристик нет.</p>
        )}

        <p className={ui.mutedSmall}>
          {p.sourceUpdatedAt && `Карточка изменена на WB: ${dateTime.format(new Date(p.sourceUpdatedAt))}. `}
          Загружено в кабинет: {dateTime.format(new Date(p.updatedAt))}.
        </p>
      </div>
    </div>
  );
}

function Gallery({ photos, title }: { photos: ProductPhoto[]; title: string }) {
  const [current, setCurrent] = useState(0);
  if (photos.length === 0)
    return (
      <div className={s.gallery}>
        <Photo alt={title} className={s.large} />
      </div>
    );
  const shown = photos[Math.min(current, photos.length - 1)];

  return (
    <div className={s.gallery}>
      <figure>
        <Photo src={shown.url} alt={title} className={cx(s.large, !shown.visible && s.hidden)} />
        {!shown.visible && <figcaption><Badge variant="secondary">Скрыто на витрине</Badge></figcaption>}
      </figure>
      {photos.length > 1 && (
        <ul className={s.thumbs} aria-label="Фото товара">
          {photos.map((ph, i) => (
            <li key={ph.id}>
              <button
                className={ph === shown ? s.current : undefined}
                aria-label={`Фото ${i + 1} из ${photos.length}${ph.visible ? "" : ", скрыто на витрине"}`}
                aria-pressed={ph === shown}
                onClick={() => setCurrent(i)}
              >
                <Photo src={ph.url} alt="" loading="lazy" className={ph.visible ? undefined : s.dim} compact />
              </button>
            </li>
          ))}
        </ul>
      )}
      <p className={ui.mutedSmall}>Фото: {photos.length}</p>
    </div>
  );
}
