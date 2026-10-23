import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

// base "./" keeps asset URLs relative so the SPA works behind the larek.tech
// path route (larek.tech/ai-b2b-saas-web/) after Traefik strips the prefix.
export default defineConfig({
  base: "./",
  plugins: [react()],
  build: { outDir: "dist" },
});
