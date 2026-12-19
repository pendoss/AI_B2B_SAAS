import { useCallback, useEffect, useState } from "react";
import { adminApi, settle } from "../../../shared/api/admin";
import type { Review } from "../../../shared/api/client";
import { useLatest } from "../../../shared/hooks/latest";
import { optimistic } from "../../../shared/hooks/optimistic";

// Отзывы товара для модерации: список страницами, показать / скрыть / закрепить.
// Правка — сразу на экране; запрос не прошёл — назад и текст ошибки.

export type ReviewsState =
  | { kind: "loading" }
  | { kind: "failed" }
  | { kind: "ready"; items: Review[]; total: number; shown: number; more: boolean };

const PAGE = 20;

/** Новый статус и счётчик нескрытых: сколько добавилось или ушло. */
function apply(s: ReviewsState, id: string, status: Review["status"], pinned: boolean): ReviewsState {
  if (s.kind !== "ready") return s;
  const before = s.items.find((r) => r.id === id);
  if (!before) return s;
  const delta = Number(status !== "hidden") - Number(before.status !== "hidden");
  return { ...s, shown: s.shown + delta, items: s.items.map((r) => (r.id === id ? { ...r, status, pinned } : r)) };
}

export function useReviews(productId: string, onUnauthorized: () => void) {
  const [state, setState] = useState<ReviewsState>({ kind: "loading" });
  const [error, setError] = useState<string>();
  const unauthorized = useLatest(onUnauthorized);
  const current = useLatest(state);

  const load = useCallback(
    async (offset: number) => {
      const res = await settle(adminApi.reviews(productId, offset, PAGE));
      if (!res.ok) {
        if (res.status === 401) return unauthorized.current();
        if (offset === 0) setState({ kind: "failed" });
        else setError("Не удалось загрузить ещё отзывы. Попробуйте ещё раз.");
        return;
      }
      setState((s) => {
        const items = [...(offset > 0 && s.kind === "ready" ? s.items : []), ...res.data.items];
        return { kind: "ready", items, total: res.data.total, shown: res.data.shown, more: items.length < res.data.total };
      });
    },
    [productId, unauthorized],
  );

  useEffect(() => {
    setState({ kind: "loading" });
    void load(0);
  }, [load]);

  /** Показать (можно закрепить первым) или скрыть отзыв. */
  const moderate = useCallback(
    async (id: string, status: "shown" | "hidden", pinned = false) => {
      setError(undefined);
      const saved = await optimistic(
        () => {
          const prev = current.current;
          setState((s) => apply(s, id, status, pinned && status === "shown"));
          return () => setState(prev);
        },
        () => adminApi.moderateReview(id, status, pinned),
        { unauthorized: () => unauthorized.current(), error: setError },
      );
      if (saved) setState((s) => apply(s, id, saved.status, saved.pinned));
    },
    [current, unauthorized],
  );

  const more = useCallback(() => {
    const s = current.current;
    if (s.kind === "ready") void load(s.items.length);
  }, [current, load]);

  return { state, error, moderate, more, retry: () => void load(0) };
}
