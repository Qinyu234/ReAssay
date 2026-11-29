# TypeScript Frontend Contract

Status: active frontend language and maintenance contract.

## Language boundary

- Hand-written frontend logic is TypeScript only.
- Markup is HTML and styling is CSS.
- JavaScript under `web/` is generated browser output. It is embedded by Go and
  must never be edited as source.
- Backend priority languages are Python 3, Rust, Go, Java, and C for ABI. The
  current Go HTTP foundation remains part of that set.

## Source and output layout

- `web/src/*.ts`: TypeScript source modules using explicit imports and exports.
- `web/src/globals.d.ts`: shared browser and domain declarations.
- `web/tsconfig.json`: strict, no-emit-on-error ES module compiler configuration.
- `web/*.js`: flat generated output loaded through one module entry in `web/index.html`.
- `web/embed.go`: embeds only browser output, CSS, and HTML.
- `test/sync.ps1`: mirrors TypeScript source and generated output for tests.

## Build contract

The canonical frontend build is:

```text
tsc -p web/tsconfig.json
```

The build must use `strict`, `noEmitOnError`, ES2020 modules, DOM libraries, and
a fixed target compatible with the supported local browsers. Source imports use
emitted `.js` specifiers and resolve back to TypeScript during compilation. No
runtime npm package, CDN, bundler, browser-side TypeScript compiler, or global
service locator is allowed.

The repository may commit generated JavaScript so the Go server remains
zero-runtime-dependency. Generated files must be reproducible from TypeScript
source and must not contain hand-maintained behavior.

If `tsc` is unavailable, type checking and reproducible generation are BLOCKED.
Manual JavaScript edits, skipped type errors, or invented compiler output are
not substitutes.

## Module boundaries

- `api.ts`: authenticated fetch, strict JSON errors, and no POST retry.
- `state.ts`: server-owned collections, UI-only state, selection, and errors.
- `format.ts`: safe HLC, date, identifier, and status formatting.
- `dialogs.ts`: native dialogs, focus management, and form controls.
- `render_*.ts`: page-specific rendering from authoritative records.
- `app.ts`: bootstrap, routing, shortcuts, focus, and bounded polling.

Domain types must describe the HTTP contract without importing Go types.
Untrusted API values remain unknown at the transport boundary and are narrowed
before use.

## Destructive maintenance

A semantic change rewrites the complete affected TypeScript function, component,
or type. Do not patch generated JavaScript, add compatibility branches, or keep
parallel old/new state paths. Update callers, tests, and contracts in the same
pass.

## Verification gates

- `tsc -p web/tsconfig.json` passes with zero errors.
- Generated JavaScript contains no TypeScript syntax and matches the source.
- Browser console and same-origin network checks pass.
- Static and real-data desktop/phone reviews use HungerG, Hy4 flash, and DeepSeek
  V4.1 Flash independently; every score is at least 9/10 with no high/medium
  findings.
- Go asset tests prove embedding, MIME types, security headers, and no-store.
