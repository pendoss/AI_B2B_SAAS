import { useCallback, useEffect, useReducer } from "react";
import { adminApi, type ApiResult } from "../../shared/api/admin";
import type { Site, SiteSummary, SiteVersion } from "../../shared/api/client";
import { useLatest } from "../../shared/hooks/latest";
import { request } from "../../shared/hooks/optimistic";
import { siteChanged } from "../../shared/site/useSiteStatus";

// Версии витрины: список, статус витрины, манифест выбранной версии, откат и снятие с публикации.

export type VersionsState = {
  status: "loading" | "ready" | "failed";
  items: SiteVersion[];
  site?: Site;
  /** Открытый JSON версии: manifest пуст — грузится */
  detail?: { number: number; manifest?: unknown; failed?: boolean };
  busy: boolean;
  notice?: { error: boolean; text: string };
};

type Patch = Partial<VersionsState> | ((s: VersionsState) => Partial<VersionsState>);

const patch = (s: VersionsState, p: Patch): VersionsState => ({ ...s, ...(typeof p === "function" ? p(s) : p) });

/** Данные и действия экрана версий; active — раздел на экране: при каждом открытии список обновляется. */
export function useVersions(onUnauthorized: () => void, active: boolean) {
  const [state, set] = useReducer(patch, { status: "loading", items: [], busy: false });
  const unauthorized = useLatest(onUnauthorized);

  const load = useCallback(async () => {
    // Повторное открытие показывает прежний список и тихо обновляет его; сбой — список остаётся.
    const on = { unauthorized: () => unauthorized.current(), error: () => set((s) => (s.status === "ready" ? {} : { status: "failed" })) };
    const versions = await request(adminApi.versions, on);
    const site = versions && (await request(adminApi.site, on));
    if (site) set({ status: "ready", items: versions.items, site });
  }, [unauthorized]);

  useEffect(() => {
    if (active) void load();
  }, [active, load]);

  async function view(number: number) {
    set({ detail: { number } });
    const only = (d: VersionsState["detail"]) => (s: VersionsState) => (s.detail?.number === number ? { detail: d } : {});
    const res = await request(() => adminApi.version(number), {
      unauthorized: () => unauthorized.current(),
      error: () => set(only({ number, failed: true })),
    });
    if (res) set(only({ number, manifest: res.manifest }));
  }

  /** Откат или снятие: после успеха — свежие список и статус. */
  async function change(send: () => Promise<ApiResult<SiteSummary>>, done: string) {
    set({ busy: true, notice: undefined });
    const on = { unauthorized: () => unauthorized.current(), error: (text: string) => set({ notice: { error: true, text } }) };
    const res = await request(send, on, "Не удалось изменить витрину. Попробуйте ещё раз.");
    set({ busy: false });
    if (!res) return;
    set({ notice: { error: false, text: done } });
    siteChanged();
    await load();
  }

  return {
    state,
    retry: () => {
      set({ status: "loading" });
      void load();
    },
    view,
    close: () => set({ detail: undefined }),
    restore: (number: number) => change(() => adminApi.restoreVersion(number), `Витрина показывает версию ${number}`),
    unpublish: () => change(adminApi.unpublish, "Витрина снята с публикации"),
  };
}
