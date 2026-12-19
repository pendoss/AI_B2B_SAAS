import { defineConfig } from "vitest/config";
import react from "@vitejs/plugin-react";

// Локально /api/wbsite-api проксируется на API (go run ./cmd/api, :8080) — тот же путь,
// что на staging; адрес API другой — VITE_API_PROXY.
const proxy = {
  "/api/wbsite-api": {
    target: process.env.VITE_API_PROXY ?? "http://localhost:8080",
    rewrite: (path: string) => path.replace(/^\/api\/wbsite-api/, ""),
  },
};

// base "/" — админка живёт с корня своего поддомена wbsite-admin.larek.tech;
// "./" из скаффолда ломает ассеты на вложенных маршрутах.
export default defineConfig({
  base: "/",
  plugins: [react()],
  // blocks/ — ссылка на блоки витрины (web/storefront/blocks): React у них наш, а не витрины.
  resolve: { dedupe: ["react", "react-dom"] },
  build: { outDir: "dist" },
  server: { proxy, fs: { allow: [".", "../storefront/blocks"] } },
  preview: { proxy },
  test: {
    setupFiles: "src/test/setup.ts",
    include: ["src/**/*.test.{ts,tsx}"], // тесты блоков — в web/storefront
    css: { include: /\.module\.css$/, modules: { classNameStrategy: "non-scoped" } }, // в тестах классы — как в файле
    // pnpm test:coverage. Пороги ниже текущих значений на несколько процентов:
    // падение покрытия роняет проверку, а не проходит незамеченным.
    coverage: {
      provider: "v8",
      include: ["src/**"],
      exclude: ["src/**/*.test.*", "src/test/**", "src/shared/api/schema.d.ts", "src/main.tsx"],
      reporter: ["text", "html", "json-summary"],
      thresholds: { lines: 95, statements: 95, branches: 88, functions: 85 },
    },
  },
});
