import { useEffect, useState } from "react";
import { adminApi, settle } from "../../../shared/api/admin";
import type { Block } from "../../../shared/api/client";
import { useLatest } from "../../../shared/hooks/latest";

// Данные превью от сервера: тот же документ, что получила бы витрина после публикации
// (товары с правками, нескрытые отзывы, рейтинг, выбор товаров сетки). Холст берёт data
// блоков отсюда, поэтому превью и витрина не расходятся; пока ответа нет — заглушки.

export type Resolved = {
  /** data блоков по id; блока нет — сервер его не собрал (например, блок товара без товаров). */
  byBlock: Record<string, Record<string, unknown>>;
  /** Название товара, на котором показан шаблон страницы товара. */
  title?: string;
  /** На витрине нет ни одного товара — страницу товара не на чем показать. */
  noProducts?: boolean;
};

const empty: Resolved = { byBlock: {} };
const DEBOUNCE_MS = 300; // ввод в поле подряд — один запрос

/** Документ страницы pageId для черновика blocks; страница товара — на товаре nmId, если он на витрине. */
export function useResolved(pageId: string | undefined, blocks: Block[] | undefined, nmId: number | undefined, onUnauthorized: () => void) {
  const [resolved, setResolved] = useState<Resolved & { pageId?: string }>(empty);
  const unauthorized = useLatest(onUnauthorized);

  useEffect(() => {
    if (!pageId || !blocks) return;
    let stale = false;
    const timer = setTimeout(() => {
      void settle(adminApi.previewPage(pageId, blocks, nmId)).then((res) => {
        if (stale) return;
        if (res.ok) {
          const byBlock: Resolved["byBlock"] = {};
          for (const b of res.data.blocks) byBlock[String(b.id)] = (b.data ?? {}) as Record<string, unknown>;
          return setResolved({ pageId, byBlock, title: String(res.data.page.title ?? "") || undefined });
        }
        if (res.status === 401) return unauthorized.current();
        if (res.status === 409) return setResolved({ pageId, byBlock: {}, noProducts: true });
        // Иная ошибка — прежние данные остаются: холст не мигает заглушками из-за сбоя сети.
      });
    }, DEBOUNCE_MS);
    return () => {
      stale = true;
      clearTimeout(timer);
    };
  }, [pageId, blocks, nmId, unauthorized]);

  return resolved.pageId === pageId ? resolved : empty; // другая страница — её данные ещё не пришли
}
