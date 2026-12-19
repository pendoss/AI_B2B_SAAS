import { Button, Input } from "@larek/ui";
import { useEffect, useRef, useState } from "react";
import { PageHeader } from "../../../shared/ui/PageHeader/PageHeader";
import { reviewsStatusText, syncStatusText } from "../../../shared/api/errors";
import { useCommands } from "../../../shared/hooks/commands";
import { useImport } from "../model/importStatus";
import { useHotkeys } from "../../../shared/hooks/hotkeys";
import { useProducts } from "../model/products";
import { useRoute } from "../../../shared/route/route";
import { ProductCard } from "../ProductCard/ProductCard";
import { ProductView } from "../ProductView/ProductView";
import { cx } from "../../../../blocks/props";
import ui from "../../../shared/ui/ui.module.css";
import s from "./Products.module.css";

// Раздел «Товары»: данные берёт из хуков, разметку карточки отдаёт ProductCard.
// Товар открывается поверх списка: список остаётся смонтированным, поэтому после
// «← Все товары» поиск, подгруженные страницы и прокрутка на месте.
export function Products({ onSignedOut }: { onSignedOut: () => void }) {
  const products = useProducts(onSignedOut);
  const cards = useImport("cards", onSignedOut, products.reload); // импорт закончился — перечитать список
  const reviews = useImport("reviews", onSignedOut);
  const run = cards.run;
  const [q, setQ] = useState("");
  const [route, go] = useRoute();
  const listScroll = useRef(0);
  const searchRef = useRef<HTMLInputElement>(null);
  const g = "Товары";
  useHotkeys([{ code: "Slash", char: "/", keys: "/", label: "Перейти к поиску товаров", group: g, run: () => searchRef.current?.focus() }], route.name === "products");
  useCommands(
    () => [
      ...(products.items.length > 0
        ? [
            { label: "Показать все товары", group: g, run: () => void products.setAll(true) },
            { label: "Скрыть все товары", group: g, run: () => void products.setAll(false) },
          ]
        : []),
      ...products.items.map((p) => ({ label: `Перейти к товару: ${p.title}`, group: g, run: () => openProduct(p.id) })),
    ],
    route.name === "products",
  );
  const picked = products.selected.length;
  const fromProduct = useRef(false);

  useEffect(() => {
    if (route.name === "product") {
      fromProduct.current = true;
      window.scrollTo(0, 0);
    } else if (fromProduct.current) {
      fromProduct.current = false;
      window.scrollTo(0, listScroll.current);
    }
  }, [route]);

  function openProduct(id: string) {
    listScroll.current = window.scrollY;
    go({ name: "product", id });
  }

  return (
    <div>
      {route.name === "product" && (
        <ProductView id={route.id} onBack={() => go({ name: "products" })} onUnauthorized={onSignedOut} onVisible={products.mark} />
      )}

      <div className={s.list} hidden={route.name === "product"}>
        <PageHeader
          title="Товары"
          secondary={
            <>
              <Button type="button" variant="outline" size="sm" disabled={cards.busy} onClick={() => void cards.refresh()}>
                Обновить карточки
              </Button>
              <Button type="button" variant="outline" size="sm" disabled={reviews.busy} onClick={() => void reviews.refresh()}>
                Обновить отзывы
              </Button>
              {products.items.length > 0 && (
                <>
                  <Button type="button" variant="outline" size="sm" onClick={() => void products.setAll(false)}>
                    Скрыть все
                  </Button>
                  <Button type="button" variant="outline" size="sm" onClick={() => void products.setAll(true)}>
                    Показать все
                  </Button>
                </>
              )}
            </>
          }
        >
          <p className={run?.status === "failed" ? ui.error : ui.muted}>{syncStatusText(run)}</p>
        </PageHeader>
        <p className={reviews.run?.status === "failed" ? ui.errorSmall : ui.mutedSmall}>{reviewsStatusText(reviews.run)}</p>
        {(cards.error || reviews.error) && (
          <p className={ui.error} role="alert">
            {cards.error ?? reviews.error}
          </p>
        )}

        <form
          className={s.search}
          onSubmit={(e) => {
            e.preventDefault();
            void products.search(q);
          }}
        >
          <Input
            ref={searchRef}
            type="search"
            aria-keyshortcuts="/"
            value={q}
            onChange={(e) => setQ(e.target.value)}
            placeholder="Название, артикул или nmID"
            aria-label="Поиск товаров"
          />
          <Button type="submit">Найти</Button>
        </form>

        <p className={products.notice?.error ? ui.error : ui.muted} role="status">
          {products.notice?.text}
        </p>
        {products.failed && <p className={ui.error}>Не удалось загрузить товары. Обновите страницу через минуту.</p>}
        {!products.failed && !products.loading && products.items.length === 0 && (
          <p className={ui.muted}>{run?.status === "running" ? "Товары появятся здесь по мере загрузки." : "Товаров не найдено."}</p>
        )}

        {products.items.length > 0 && (
          <>
            {/* Выбраны товары — вместо счётчика действия над ними (как в Linear); Shift+клик — отрезок */}
            <div className={cx(ui.toolbar, s.selection, picked > 0 && s.bulk)}>
              <p className={ui.muted} role="status">
                {picked ? `Выбрано ${picked}` : `Показано ${products.items.length} из ${products.total}`}
              </p>
              {picked > 0 && (
                <>
                  <Button type="button" variant="ghost" size="sm" onClick={products.clearSelection}>
                    Снять выбор
                  </Button>
                  <Button type="button" variant="outline" size="sm" onClick={() => void products.setSelected(false)}>
                    Скрыть выбранные
                  </Button>
                  <Button type="button" variant="outline" size="sm" onClick={() => void products.setSelected(true)}>
                    Показать выбранные
                  </Button>
                </>
              )}
            </div>
            <ul className={s.grid}>
              {products.items.map((p) => (
                <ProductCard
                  key={p.id}
                  product={p}
                  selected={products.selected.includes(p.id)}
                  onSelect={(range) => products.select(p.id, range)}
                  onOpen={openProduct}
                  onVisible={(v) => void products.setVisible(p.id, v)}
                />
              ))}
            </ul>
            {products.cursor && (
              <Button variant="outline" disabled={products.loading} onClick={() => void products.more()}>
                {products.loading ? "Загружаем…" : "Показать ещё"}
              </Button>
            )}
          </>
        )}
      </div>
    </div>
  );
}
