import { useCallback, useEffect, useRef, useState } from "react";
import { adminApi, settle, type ApiResult } from "../../../shared/api/admin";
import type { ProductListItem } from "../../../shared/api/client";
import { noSelection, pick } from "./selection";
import { before, restore, withVisible } from "./visibility";
import { useLatest } from "../../../shared/hooks/latest";
import { optimistic } from "../../../shared/hooks/optimistic";

const PAGE = 50;

/** Список товаров с поиском, «Показать ещё» и выбором нескольких; 401 — onUnauthorized. */
export function useProducts(onUnauthorized: () => void) {
  const [items, setItems] = useState<ProductListItem[]>([]);
  const [total, setTotal] = useState(0);
  const [cursor, setCursor] = useState<string | undefined>();
  const [loading, setLoading] = useState(true);
  const [failed, setFailed] = useState(false);
  const query = useRef("");
  const [notice, setNotice] = useState<{ error: boolean; text: string }>();
  const [selection, setSelection] = useState(noSelection);
  const latest = useLatest(items);

  const load = useCallback(
    async (reset: boolean, after?: string) => {
      setLoading(true);
      setFailed(false);
      const res = await settle(adminApi.products({ limit: PAGE, cursor: reset ? undefined : after, q: query.current || undefined }));
      setLoading(false);
      if (!res.ok && res.status === 401) return onUnauthorized();
      if (!res.ok) return setFailed(true);
      setItems((prev) => (reset ? res.data.items : [...prev, ...res.data.items]));
      if (reset) setSelection(noSelection); // новый список — прежний выбор к нему не относится
      setTotal(res.data.total);
      setCursor(res.data.nextCursor);
    },
    [onUnauthorized],
  );

  useEffect(() => {
    void load(true);
  }, [load]);

  /** Отметить сразу, отправить, при ошибке вернуть отметки и показать текст. */
  function change<T>(visible: boolean, ids: string[] | undefined, send: () => Promise<ApiResult<T>>) {
    setNotice(undefined);
    return optimistic(
      () => {
        const prev = before(latest.current, visible, ids);
        setItems((list) => withVisible(list, visible, ids));
        return () => setItems((list) => restore(list, prev));
      },
      send,
      { unauthorized: onUnauthorized, error: (text) => setNotice({ error: true, text }) },
    );
  }

  /** Показать или скрыть выбранные (ids) или все товары; итог — число изменённых. */
  async function bulk(visible: boolean, ids?: string[]) {
    const res = await change(visible, ids, () => (ids ? adminApi.setVisibleMany(ids, visible) : adminApi.setVisibleAll(visible)));
    if (res) setNotice({ error: false, text: `${visible ? "Показано" : "Скрыто"} товаров: ${res.changed}` });
  }

  return {
    items,
    total,
    cursor,
    loading,
    failed,
    reload: () => load(true),
    search: (q: string) => {
      query.current = q.trim();
      return load(true);
    },
    more: () => load(false, cursor),
    notice,
    setVisible: (id: string, visible: boolean) => change(visible, [id], () => adminApi.setVisible(id, visible)),
    setAll: (visible: boolean) => bulk(visible),
    selected: selection.ids,
    /** range — Shift+клик: отрезок от прошлого отмеченного. */
    select: (id: string, range: boolean) => setSelection((s) => pick(s, latest.current.map((p) => p.id), id, range)),
    clearSelection: () => setSelection(noSelection),
    setSelected: (visible: boolean) => bulk(visible, selection.ids),
    /** Отметка изменилась на экране товара — обновить список без запроса. */
    mark: (id: string, visible: boolean) => setItems((list) => withVisible(list, visible, [id])),
  };
}
