// Build the prebuilt chat bundle committed to the repo.
// Run on a dev machine only: cd web-src && npm install && npm run build
// Company install (clone + install.sh/ps1) never runs npm and never
// touches the network; Go embeds the committed bundle.
import { build } from "esbuild";
import { statSync } from "node:fs";

await build({
  entryPoints: ["src/main.jsx"],
  bundle: true,
  minify: true,
  format: "iife",
  target: ["es2020"],
  jsx: "automatic",
  outfile: "../internal/core/assets/chat.bundle.js",
  define: { "process.env.NODE_ENV": '"production"' },
  legalComments: "linked",
  banner: { js: "/* HerdingCats chat bundle. Third-party licenses: see THIRD_PARTY_NOTICES.md in the repo root. */" },
});
const kb = (statSync("../internal/core/assets/chat.bundle.js").size / 1024).toFixed(0);
console.log(`chat.bundle.js ${kb} KB`);
