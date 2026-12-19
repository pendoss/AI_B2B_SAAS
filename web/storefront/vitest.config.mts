import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";

export default defineConfig({
  plugins: [react()],
  test: {
    environment: "jsdom",
    css: { include: /\.module\.css$/, modules: { classNameStrategy: "non-scoped" } }, // в тестах классы — как в файле
  },
});
