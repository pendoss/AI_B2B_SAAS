// Адрес API вычисляется в рантайме: образ админки один на все окружения,
// а build_env у static одинаковый для prod и staging.
// Локально API идёт через прокси vite (vite.config.ts) с того же origin, что и админка:
// без CORS и запросов на другой порт.
export function apiBase(loc: Pick<Location, "hostname" | "origin"> = window.location): string {
  if (loc.hostname === "localhost" || loc.hostname === "127.0.0.1") return `${loc.origin}/api/wbsite-api`;
  if (loc.hostname.endsWith(".k.larek.tech")) return `${loc.origin}/api/wbsite-api`; // staging, LAN
  return "https://wbsite-api.larek.tech";
}
