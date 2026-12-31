import { execSync } from "node:child_process";
import fs from "node:fs";
import path from "node:path";
import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

function readVersion(): string {
  try {
    return fs.readFileSync(path.resolve(import.meta.dirname, "../VERSION"), "utf8").trim() || "0.7.1";
  } catch {
    return "0.7.1";
  }
}

function readCommit(): string {
  try {
    return execSync("git rev-parse --short=7 HEAD", { cwd: path.resolve(import.meta.dirname, "..") })
      .toString()
      .trim();
  } catch {
    return "";
  }
}

export default defineConfig({
  base: process.env.VITE_BASE || "/",
  plugins: [react()],
  define: {
    __KF_VERSION__: JSON.stringify(process.env.KF_VERSION || readVersion()),
    __KF_COMMIT__: JSON.stringify(process.env.KF_COMMIT || readCommit()),
    __KF_WASM__: JSON.stringify(process.env.VITE_WASM_MODE === "1"),
  },
  server: {
    port: 5173,
    proxy: {
      "/api": { target: "http://127.0.0.1:8090", ws: true },
    },
  },
  build: {
    outDir: "dist",
    emptyOutDir: true,
    rollupOptions: {
      output: {
        manualChunks(id: string) {
          if (!id.includes("node_modules")) return undefined;
          if (/node_modules\/@xterm\//.test(id)) return "xterm";
          if (/node_modules\/(react-markdown|remark-|rehype-|unified|micromark|mdast-|hast-|unist-|vfile)/.test(id)) return "markdown";
          if (/node_modules\/(react|react-dom|scheduler)\//.test(id)) return "react";
          return undefined;
        },
      },
    },
  },
});
