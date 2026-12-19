import { useSyncExternalStore } from "react";

// Маршруты кабинета без библиотеки: их немного, а адрес нужен, чтобы ссылкой можно было
// поделиться и вернуться кнопкой «Назад» браузера. На проде nginx static (spa = true)
// отдаёт index.html на любой путь.
// Маршрут — общий для всех компонентов: адрес хранит браузер, компоненты подписываются.

export type BuilderPage = "catalog" | "product";

export type Route =
  | { name: "products" }
  | { name: "product"; id: string }
  | { name: "builder"; page: BuilderPage }
  | { name: "versions" };

const PRODUCT = /^\/products\/([0-9a-f-]{36})\/?$/i;

export function parseRoute(pathname: string): Route {
  const m = PRODUCT.exec(pathname);
  if (m) return { name: "product", id: m[1].toLowerCase() };
  if (/^\/builder\/?$/.test(pathname)) return { name: "builder", page: "catalog" };
  if (/^\/builder\/product\/?$/.test(pathname)) return { name: "builder", page: "product" };
  if (/^\/versions\/?$/.test(pathname)) return { name: "versions" };
  return { name: "products" };
}

export function routePath(r: Route): string {
  switch (r.name) {
    case "product":
      return `/products/${r.id}`;
    case "builder":
      return r.page === "product" ? "/builder/product" : "/builder";
    case "versions":
      return "/versions";
    default:
      return "/";
  }
}

const listeners = new Set<() => void>();
let cached: { path: string; route: Route } | undefined;

function snapshot(): Route {
  const path = window.location.pathname;
  if (cached?.path !== path) cached = { path, route: parseRoute(path) };
  return cached.route;
}

function subscribe(listener: () => void) {
  listeners.add(listener);
  if (listeners.size === 1) window.addEventListener("popstate", emit);
  return () => {
    listeners.delete(listener);
    if (listeners.size === 0) window.removeEventListener("popstate", emit);
  };
}

function emit() {
  listeners.forEach((l) => l());
}

/** Переход с записью в историю браузера. */
export function navigate(r: Route) {
  const path = routePath(r);
  if (path !== window.location.pathname) window.history.pushState(null, "", path);
  emit();
}

/** Текущий маршрут и переход. */
export function useRoute(): [Route, (r: Route) => void] {
  return [useSyncExternalStore(subscribe, snapshot), navigate];
}

/** Обычный клик по ссылке — переход внутри кабинета; с Ctrl/Cmd/Shift или средней кнопкой — как у браузера. */
export function isPlainClick(e: { button: number; metaKey: boolean; ctrlKey: boolean; shiftKey: boolean; altKey: boolean }) {
  return e.button === 0 && !e.metaKey && !e.ctrlKey && !e.shiftKey && !e.altKey;
}
