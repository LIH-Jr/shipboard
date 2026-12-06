import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";

// The Go server embeds the build, so it goes straight into its folder.
export default defineConfig({
  plugins: [react(), tailwindcss()],
  build: { outDir: "../internal/web/dist", emptyOutDir: false },
  server: { proxy: { "/api": "http://localhost:8080" } },
});
