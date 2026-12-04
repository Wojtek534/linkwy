// editor/build.ts — bundles the note editor from its pinned dependencies.
//
//   node build.ts
//
// Reads src/editor.ts and node_modules; writes ../static/vendor/editor.min.js.
// Exit 0 built, nonzero on failure. Node >= 26; npm ci installs the locked dependencies.

import { build } from "esbuild";

await build({
  entryPoints: ["src/editor.ts"],
  outfile: "../static/vendor/editor.min.js",
  bundle: true,
  format: "esm",
  target: "es2022",
  minify: true,
  legalComments: "eof",
});
