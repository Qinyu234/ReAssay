import { build } from "esbuild";
import { cp, mkdir, rm } from "node:fs/promises";

await rm("dist", { recursive: true, force: true });
await mkdir("dist", { recursive: true });

await build({
  entryPoints: ["src/main.ts"],
  bundle: true,
  format: "esm",
  target: "es2022",
  outfile: "dist/app.js",
  sourcemap: true,
  legalComments: "none",
});

await build({
  entryPoints: ["src/preview/main.ts"],
  bundle: true,
  format: "esm",
  target: "es2022",
  outfile: "dist/preview.js",
  sourcemap: true,
  legalComments: "none",
});

await build({
  entryPoints: ["src/edit/main.ts"],
  bundle: true,
  format: "esm",
  target: "es2022",
  outfile: "dist/edit.js",
  sourcemap: true,
  legalComments: "none",
});

await build({
  entryPoints: ["src/brief/main.ts"],
  bundle: true,
  format: "esm",
  target: "es2022",
  outfile: "dist/brief.js",
  sourcemap: true,
  legalComments: "none",
});

await build({
  entryPoints: ["src/authority/main.ts"],
  bundle: true,
  format: "esm",
  target: "es2022",
  outfile: "dist/authority.js",
  sourcemap: true,
  legalComments: "none",
});

await build({
  entryPoints: ["src/search/main.ts"],
  bundle: true,
  format: "esm",
  target: "es2022",
  outfile: "dist/search.js",
  sourcemap: true,
  legalComments: "none",
});

await cp("index.html", "dist/index.html");
await cp("preview.html", "dist/preview.html");
await cp("edit.html", "dist/edit.html");
await cp("brief.html", "dist/brief.html");
await cp("authority.html", "dist/authority.html");
await cp("search.html", "dist/search.html");
await cp("src/style.css", "dist/app.css");
await cp("src/preview/style.css", "dist/preview.css");
await cp("src/edit/style.css", "dist/edit.css");
await cp("src/brief/style.css", "dist/brief.css");
await cp("src/authority/style.css", "dist/authority.css");
await cp("src/search/style.css", "dist/search.css");
// Assay face (kernel-backed; the static v0.1 prototype stays under docs/design/)
await build({
  entryPoints: ["src/assay/main.ts"],
  bundle: true,
  format: "esm",
  target: "es2022",
  outfile: "dist/assay.js",
  sourcemap: true,
  legalComments: "none",
});

await cp("assay.html", "dist/assay.html");
await cp("src/assay/style.css", "dist/assay.css");
// 选择带（仓库 + 时间段）：所有脸共用这一份样式。
await cp("src/picker.css", "dist/picker.css");
console.log("built web/dist");
