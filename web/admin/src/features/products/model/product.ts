import { useCallback, useEffect, useState } from "react";
import { adminApi, settle, type ApiResult } from "../../../shared/api/admin";
import type { Product } from "../../../shared/api/client";
import { useLatest } from "../../../shared/hooks/latest";
import { optimistic } from "../../../shared/hooks/optimistic";

export type ProductState =
  | { kind: "loading" }
  | { kind: "ready"; product: Product }
  | { kind: "not-found" }
  | { kind: "failed" };

/** Товар целиком по id; 401 — onUnauthorized. Смена id — новая загрузка, устаревший ответ отбрасывается. */
export function useProduct(id: string, onUnauthorized: () => void) {
  const [state, setState] = useState<ProductState>({ kind: "loading" });
  const [attempt, setAttempt] = useState(0);
  const unauthorized = useLatest(onUnauthorized); // новая функция у родителя не перезапускает загрузку
  const current = useLatest(state);
  const [error, setError] = useState<string>();

  useEffect(() => {
    let stale = false;
    setState({ kind: "loading" });
    void settle(adminApi.product(id)).then((res) => {
      if (stale) return;
      if (res.ok) return setState({ kind: "ready", product: res.data });
      if (res.status === 401) return unauthorized.current();
      setState({ kind: res.status === 404 ? "not-found" : "failed" });
    });
    return () => {
      stale = true;
    };
  }, [id, attempt, unauthorized]);

  /** Правка товара: сразу на экране, при ошибке — назад и текст. */
  async function change(patch: Partial<Product>, request: () => Promise<ApiResult<Product>>) {
    setError(undefined);
    const saved = await optimistic(
      () => {
        const prev = current.current;
        setState((s) => (s.kind === "ready" ? { ...s, product: { ...s.product, ...patch } } : s));
        return () => setState(prev);
      },
      request,
      { unauthorized: () => unauthorized.current(), error: setError },
    );
    if (saved) setState({ kind: "ready", product: saved });
    return saved;
  }

  return {
    state,
    retry: useCallback(() => setAttempt((n) => n + 1), []),
    error,
    /** Показать или скрыть товар. */
    setVisible: (visible: boolean) => change({ visible }, () => adminApi.setVisible(id, visible)),
    /** Включить или выключить отзывы товара на витрине. */
    setReviewsVisible: (reviewsVisible: boolean) => change({ reviewsVisible }, () => adminApi.setReviewsVisible(id, reviewsVisible)),
  };
}
