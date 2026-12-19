import { defineConfig } from "@playwright/test";
import { ADMIN, API, STOREFRONT, port } from "./stand.ts";

// Прод-сборки обеих частей на ложном API с эталонами testdata/pages.
// Адрес витрины свой на каждый запуск: Next хранит прочитанное на диске и отдал бы прошлый эталон.
process.env.RUN ??= Date.now().toString(36).slice(-6);

const server = (command: string, cwd: string, url: string, env: Record<string, string> = {}) => ({
  command, cwd, url, env, reuseExistingServer: !process.env.CI,
});

export default defineConfig({
  testDir: ".",
  globalSetup: "./api.ts",
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  reporter: "list",
  use: { browserName: "chromium", locale: "ru-RU", timezoneId: "UTC", contextOptions: { reducedMotion: "reduce" } },
  webServer: [
    server(`pnpm exec vite preview --host 127.0.0.1 --port ${port(ADMIN)} --strictPort`, "../admin", ADMIN, { VITE_API_PROXY: API }),
    // Статика рядом с server.js — как её кладёт Dockerfile витрины.
    server("cp -R .next/static .next/standalone/.next/ && node .next/standalone/server.js", "../storefront", `${STOREFRONT}/healthz`, {
      PORT: port(STOREFRONT), HOSTNAME: "127.0.0.1", SVC_WBSITE_API_URL: API,
    }),
  ],
});
