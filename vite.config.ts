import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";

export default defineConfig({
  root: "web",
  plugins: [react()],
  server: {
    port: 5173,
    proxy: {
      "/api": "http://localhost:8080",
      "/media": "http://localhost:8080"
    }
  },
  build: {
    outDir: "dist",
    emptyOutDir: false
  },
  test: {
    environment: "jsdom",
    globals: true
  }
});
