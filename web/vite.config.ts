import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { defineConfig } from "vitest/config";
import { proxiedOrigin } from "./src/lib/dev-proxy";

const DIRNAME = path.dirname(fileURLToPath(import.meta.url));
const DEV_TARGET = process.env.ACP_DASHBOARD_URL ?? "http://127.0.0.1:6900";

export default defineConfig({
  plugins: [react(), tailwindcss()],
  resolve: {
    alias: {
      "@": path.resolve(DIRNAME, "./src"),
    },
  },
  base: "/",
  server: {
    proxy: {
      "/api": {
        target: DEV_TARGET,
        changeOrigin: true,
        configure: (proxy) => {
          proxy.on("proxyReq", (proxyReq, req) => {
            const origin = proxiedOrigin(req.headers.origin, req.headers.host, DEV_TARGET);
            if (origin) proxyReq.setHeader("origin", origin);
          });
        },
      },
    },
  },
  build: {
    outDir: "dist",
    emptyOutDir: false,
    assetsInlineLimit: 0,
  },
  test: {
    environment: "jsdom",
    setupFiles: ["./src/test-setup.ts"],
    globals: true,
  },
});