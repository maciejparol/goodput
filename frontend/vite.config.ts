import { svelte } from "@sveltejs/vite-plugin-svelte";
import { defineConfig } from "vitest/config";

const backend = "http://localhost:8080";

export default defineConfig({
  base: "./",
  plugins: [svelte()],
  worker: { format: "es" },
  server: {
    proxy: { "/api": { target: backend, ws: true } },
  },
});
