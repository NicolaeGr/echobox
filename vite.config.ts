import { defineConfig, PluginOption } from "vite";
import path from "path";
import fs from "fs";

const ASSETS_SRC = path.resolve(__dirname, "assets");
function scanEntries(
  dir: string,
  exts = [".js", ".ts", ".css"],
): Record<string, string> {
  const entries: Record<string, string> = {};

  function walk(currentDir: string) {
    for (const name of fs.readdirSync(currentDir)) {
      const full = path.join(currentDir, name);
      const stat = fs.statSync(full);
      if (stat.isDirectory()) {
        walk(full);
      } else if (exts.includes(path.extname(full))) {
        const rel = path.relative(ASSETS_SRC, full).replace(/\\/g, "/");
        entries[rel] = full; // preserve folder structure in entry name
      }
    }
  }

  walk(dir);
  return entries;
}

export default defineConfig({
  build: {
    outDir: "web/static",
    assetsDir: "assets",
    emptyOutDir: true,
    manifest: true,
    rollupOptions: {
      input: scanEntries(ASSETS_SRC),
      preserveEntrySignatures: "strict",
      output: {
        entryFileNames: "[name]-[hash].js",
        chunkFileNames: "[name]-[hash].js",
        assetFileNames: "[name]-[hash][extname]",
      },
    },
  },
});
