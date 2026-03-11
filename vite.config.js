import { defineConfig } from "vite";

export default defineConfig({
  build: {
    outDir: "web/static",
    manifest: true,
    rollupOptions: {
      input: "assets/main.js",
    },
  },
});
