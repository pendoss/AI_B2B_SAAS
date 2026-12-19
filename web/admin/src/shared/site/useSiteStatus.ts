import { useEffect, useState } from "react";
import { adminApi } from "../api/admin";
import { siteState, type SiteState } from "./siteState";
import { useLatest } from "../hooks/latest";
import { request } from "../hooks/optimistic";
import { createRegistry } from "../hooks/registry";

// Статус витрины для шапки кабинета. Хуки, которые меняют витрину (сохранение страницы,
// публикация, откат, снятие), сообщают об этом siteChanged() — статус перечитывается сразу,
// без опроса по таймеру и без лишних запросов, пока ничего не менялось.

const watchers = createRegistry<() => void>();

/** Витрина изменилась — перечитать статус. */
export function siteChanged() {
  watchers.get().forEach((reload) => reload());
}

/** Статус витрины; undefined — ещё не загружен или не загрузился (строка в шапке пустая). */
export function useSiteStatus(onUnauthorized: () => void): SiteState | undefined {
  const [state, setState] = useState<SiteState>();
  const unauthorized = useLatest(onUnauthorized);

  useEffect(() => {
    let alive = true;
    const on = { unauthorized: () => unauthorized.current(), error: () => undefined };
    const load = async () => {
      const versions = await request(adminApi.versions, on);
      const site = versions && (await request(adminApi.site, on));
      if (alive && site) setState(siteState(site, versions.items));
    };
    void load();
    const remove = watchers.add([load]);
    return () => {
      alive = false;
      remove();
    };
  }, [unauthorized]);

  return state;
}
