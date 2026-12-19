import { useCallback, useEffect, useReducer, useRef } from "react";
import { adminApi, settle } from "../../../shared/api/admin";
import type { Block, FieldError, Page, Product, ProductListItem, Site } from "../../../shared/api/client";
import { defaultAccent, type Accent, type PageKind } from "./registry";
import { useLatest } from "../../../shared/hooks/latest";
import { optimistic } from "../../../shared/hooks/optimistic";
import { siteChanged } from "../../../shared/site/useSiteStatus";

// Состояние конструктора: черновики двух страниц, выбранный блок, сохранение.
// Правки — в редьюсере, запросы — в хуке; экран только показывает и вызывает действия.

export type PageState = { id: string; kind: PageKind; title: string; saved: Block[]; draft: Block[]; errors: FieldError[] };

export type BuilderState = {
  status: "loading" | "ready" | "failed";
  pages: Partial<Record<PageKind, PageState>>;
  selected: Partial<Record<PageKind, string>>;
  saving?: PageKind;
  notice?: { page: PageKind; kind: "ok" | "error"; text: string };
  /** Прежние черновики для «Отменить» (⌘Z); ввод в одно поле подряд — один шаг. */
  history: Partial<Record<PageKind, { blocks: Block[]; key?: string }[]>>;
  /** Цвет магазина: сохраняется сразу, без кнопки «Сохранить»; accentError — запрос не прошёл. */
  accent: Accent;
  accentError?: string;
};

export type BuilderAction =
  | { type: "loaded"; site: Site }
  | { type: "failed" }
  | { type: "edit"; page: PageKind; blocks: Block[]; select?: string; clearError?: { blockId: string; field: string } }
  | { type: "select"; page: PageKind; id?: string }
  | { type: "discard"; page: PageKind }
  | { type: "undo"; page: PageKind }
  | { type: "saving"; page: PageKind }
  | { type: "saved"; page: PageKind; result: Page }
  | { type: "rejected"; page: PageKind; errors: FieldError[]; text: string }
  | { type: "accent"; accent: Accent }
  | { type: "accentFailed"; text: string };

export const initialBuilder: BuilderState = { status: "loading", pages: {}, selected: {}, history: {}, accent: defaultAccent };

const UNDO_STEPS = 50;

function patchPage(s: BuilderState, page: PageKind, patch: Partial<PageState>): BuilderState {
  const ps = s.pages[page];
  return ps ? { ...s, pages: { ...s.pages, [page]: { ...ps, ...patch } } } : s;
}

export function builderReducer(s: BuilderState, a: BuilderAction): BuilderState {
  switch (a.type) {
    case "loaded": {
      const pages: BuilderState["pages"] = {};
      for (const p of a.site.pages) {
        if (p.kind === "catalog" || p.kind === "product") {
          pages[p.kind] = { id: p.id, kind: p.kind, title: p.title, saved: p.blocks, draft: p.blocks, errors: [] };
        }
      }
      return { ...s, status: "ready", pages, history: {}, accent: a.site.theme?.accent ?? defaultAccent };
    }
    case "failed":
      return { ...s, status: "failed" };
    case "edit": {
      const ps = s.pages[a.page];
      if (!ps) return s;
      const ids = new Set(a.blocks.map((b) => b.id));
      const errors = ps.errors.filter(
        (e) =>
          (!e.blockId || ids.has(e.blockId)) && // ошибки удалённого блока уходят вместе с ним
          !(a.clearError && e.blockId === a.clearError.blockId && e.field === a.clearError.field),
      );
      const next = patchPage(s, a.page, { draft: a.blocks, errors });
      const selected = a.select !== undefined ? a.select : ids.has(s.selected[a.page] ?? "") ? s.selected[a.page] : undefined;
      const key = a.clearError && `${a.clearError.blockId}.${a.clearError.field}`;
      const stack = s.history[a.page] ?? [];
      const steps = key && stack[stack.length - 1]?.key === key ? stack : [...stack, { blocks: ps.draft, key }].slice(-UNDO_STEPS);
      return { ...next, selected: { ...s.selected, [a.page]: selected }, notice: undefined, history: { ...s.history, [a.page]: steps } };
    }
    case "undo": {
      const stack = s.history[a.page] ?? [];
      const prev = stack[stack.length - 1];
      if (!prev) return s;
      const back = builderReducer(s, { type: "edit", page: a.page, blocks: prev.blocks });
      return { ...back, history: { ...s.history, [a.page]: stack.slice(0, -1) } };
    }
    case "select":
      return { ...s, selected: { ...s.selected, [a.page]: a.id } };
    case "discard": {
      const ps = s.pages[a.page];
      if (!ps) return s;
      const next = patchPage(s, a.page, { draft: ps.saved, errors: [] });
      const keep = ps.saved.some((b) => b.id === s.selected[a.page]);
      return { ...next, selected: { ...s.selected, [a.page]: keep ? s.selected[a.page] : undefined }, notice: undefined, history: { ...s.history, [a.page]: [] } };
    }
    case "saving":
      return { ...s, saving: a.page, notice: undefined };
    case "saved":
      return { ...patchPage(s, a.page, { saved: a.result.blocks, errors: [] }), saving: undefined, notice: { page: a.page, kind: "ok", text: "Сохранено" } };
    case "rejected":
      return { ...patchPage(s, a.page, { errors: a.errors }), saving: undefined, notice: { page: a.page, kind: "error", text: a.text } };
    case "accent":
      return { ...s, accent: a.accent, accentError: undefined };
    case "accentFailed":
      return { ...s, accentError: a.text };
  }
}

/** Данные и действия конструктора; 401 на любом запросе — onUnauthorized. */
export function useBuilder(onUnauthorized: () => void) {
  const [state, dispatch] = useReducer(builderReducer, initialBuilder);
  const unauthorized = useLatest(onUnauthorized);
  const stateRef = useLatest(state);

  const [preview, setPreview] = useReducer(
    (p: { products: ProductListItem[]; sample?: Product }, patch: Partial<{ products: ProductListItem[]; sample?: Product }>) => ({ ...p, ...patch }),
    { products: [] },
  );

  /** Показать страницу товара на примере этого товара; выбрали другой, пока грузился, — останется последний. */
  const wanted = useRef<string>();
  const pickSample = useCallback(
    async (id: string) => {
      wanted.current = id;
      const res = await settle(adminApi.product(id));
      if (wanted.current !== id) return;
      if (res.ok) setPreview({ sample: res.data });
      else if (res.status === 401) unauthorized.current();
    },
    [unauthorized],
  );

  const load = useCallback(async () => {
    const res = await settle(adminApi.site());
    if (res.ok) return dispatch({ type: "loaded", site: res.data });
    if (res.status === 401) return unauthorized.current();
    dispatch({ type: "failed" });
  }, [unauthorized]);

  useEffect(() => {
    let stale = false; // экран закрыли — поздние ответы не трогают состояние
    void load();
    // Товары для превью и пример товара для шаблона страницы товара; без них холст тоже работает.
    void adminApi
      .products({ limit: 200 })
      .then((res) => {
        if (stale || !res.ok) return;
        setPreview({ products: res.data.items });
        // Пример — товар, который будет на витрине: сервер строит превью на видимом товаре.
        const items = res.data.items;
        const withPhoto =
          items.find((p) => p.visible && p.status === "active" && p.photosCount > 0) ??
          items.find((p) => p.visible && p.status === "active") ??
          items.find((p) => p.photosCount > 0 && p.status === "active") ??
          items[0];
        if (withPhoto) void pickSample(withPhoto.id);
      })
      .catch(() => undefined);
    return () => {
      stale = true;
    };
  }, [load, pickSample]);

  const save = useCallback(async (page: PageKind) => {
    const ps = stateRef.current.pages[page];
    if (!ps) return;
    dispatch({ type: "saving", page });
    const res = await settle(adminApi.savePage(ps.id, ps.draft));
    if (res.ok) {
      dispatch({ type: "saved", page, result: res.data });
      return siteChanged(); // шапка покажет «Есть неопубликованные изменения»
    }
    if (res.status === 401) return unauthorized.current();
    if (res.status === 422) {
      const errors = res.problem?.errors ?? [];
      return dispatch({ type: "rejected", page, errors, text: res.problem?.title ?? "Страница не сохранена: исправьте ошибки в блоках" });
    }
    dispatch({ type: "rejected", page, errors: [], text: "Не удалось сохранить. Проверьте связь и попробуйте ещё раз." });
  }, [stateRef, unauthorized]);

  /** Цвет магазина: сразу на холсте, ошибка запроса — прежний цвет и текст. */
  const setAccent = useCallback(
    (accent: Accent) => {
      const prev = stateRef.current.accent;
      void optimistic(
        () => (dispatch({ type: "accent", accent }), () => dispatch({ type: "accent", accent: prev })),
        () => adminApi.updateSite({ accent }),
        { unauthorized: () => unauthorized.current(), error: (text) => dispatch({ type: "accentFailed", text }) },
      );
    },
    [stateRef, unauthorized],
  );

  return { state, dispatch, preview, pickSample, save, setAccent, reload: load };
}
