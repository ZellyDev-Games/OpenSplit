import { fileURLToPath } from "node:url";
import wails from "@wailsio/runtime/plugins/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

// https://vitejs.dev/config/
export default defineConfig({
    server: {
        host: "127.0.0.1",
        port: Number(process.env.WAILS_VITE_PORT) || 9245,
        strictPort: true,
    },
    resolve: {
        alias: {
            "@bindings": fileURLToPath(new URL("./bindings/github.com/zellydev-games/opensplit", import.meta.url)),
        },
    },
    plugins: [react(), wails("./bindings")],
    test: {
        environment: "jsdom",
        setupFiles: "./src/test/setupTests.ts",
        globals: true,
    },
});
