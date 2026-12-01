import path from "node:path";
import { fileURLToPath } from "node:url";
import vue from "@vitejs/plugin-vue";
import { defineConfig } from "vite";
import { elementPlusPlugins } from "./vite-element-plus";
import { legalMarkdownPlugin } from "./vite-plugin-legal-md";

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(__dirname, "..");

/** Default Wails dev bridge (see wails.json `devServer`, default localhost:34115). */
const defaultWailsDevTarget =
  process.env.VITE_WAILS_DEVSERVER_URL ?? "http://localhost:34115";

export default defineConfig(({ command, mode }) => ({
  plugins: [
    vue(),
    ...elementPlusPlugins(),
    legalMarkdownPlugin(repoRoot),
    {
      name: "wails-dev-ipc-scripts",
      transformIndexHtml(html) {
        // Production `wails build` lets the Go asset server inject these; avoid duplicates.
        if (command !== "serve") {
          return html;
        }
        // Playwright: `pnpm run dev:e2e` (vite --mode e2e) — mock `window.go`; skip Wails so bindings detection stays off.
        if (mode === "e2e") {
          return html;
        }
        if (html.includes('src="/wails/ipc.js"')) {
          return html;
        }
        return html.replace(
          "</head>",
          '  <script src="/wails/ipc.js"></script>\n  <script src="/wails/runtime.js"></script>\n</head>',
        );
      },
    },
  ],
  root: __dirname,
  base: "./",
  build: {
    outDir: "dist",
    emptyOutDir: true,
  },
  resolve: {
    alias: {
      "@": path.resolve(__dirname, "src"),
    },
  },
  server: {
    port: 5173,
    strictPort: true,
    // `wailsjs/` is generated (gitignored). Vite 8 refuses to serve gitignored URLs unless allowlisted.
    fs: {
      allow: [repoRoot, path.resolve(__dirname, "wailsjs")],
    },
    proxy: {
      // WebSocket IPC must match `window.location.host + "/wails/ipc"` (see wails ipc_websocket).
      "/wails/ipc": {
        target: defaultWailsDevTarget,
        changeOrigin: true,
        ws: true,
      },
      // Prefix `/wails` also matches `/wailsjs/*` (generated TS bindings). Those must be
      // served by Vite from disk, not proxied to the Wails dev server (E2E / vite only).
      "/wails": {
        target: defaultWailsDevTarget,
        changeOrigin: true,
        ws: true,
        bypass(req) {
          const url = req.url ?? "";
          if (url.startsWith("/wailsjs")) {
            return false;
          }
        },
      },
    },
  },
}));
