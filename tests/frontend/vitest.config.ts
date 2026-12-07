/**
 * ReAssay frontend test suite — vitest config TEMPLATE.
 *
 * Phase 1 (this file lives in `tests/frontend/`, the suite has its own
 * `node_modules`): `@` resolves to `../app/src` so the suite exercises the
 * builder's real components.
 *
 * Phase 2 (integration): copy to `<repo>/app/vitest.config.ts` and set
 * `appSrc = './src'`. Nothing else changes.
 *
 * ## Why the config looks like this
 *
 * A test suite that lives next to its app but installs its own copy of React
 * loads **two React instances**: one for `@testing-library/react` (suite) and one
 * for the components (app). Two copies mean two `ReactCurrentDispatcher` objects,
 * and every hook throws
 *   `Cannot read properties of null (reading 'useEffect' | 'useCallback')`.
 *
 * Aliasing the bare specifier is not sufficient, because `@tanstack/*`,
 * `zustand` and `@radix-ui/*` are *externalized* by vitest's default server and
 * then resolve `react` with Node's own algorithm — bypassing the alias entirely.
 *
 * The fix that actually holds: every runtime package resolves to the **app's**
 * copy (which the app's own `node_modules` already contains, because the SPA is
 * built from it), and the packages that import React are **inlined** so they pass
 * through vite's resolver instead of Node's.
 *
 * Platform note: globs are relative POSIX-style strings on purpose. Passing
 * `path.resolve(...)` into `test.include` yields backslashes on Windows and vitest
 * matches nothing — a silent zero-test run is worse than a red one.
 */
import { defineConfig } from 'vitest/config';
import react from '@vitejs/plugin-react';
import { createRequire } from 'node:module';
import { fileURLToPath } from 'node:url';
import path from 'node:path';

const here = path.dirname(fileURLToPath(import.meta.url));
const appRoot = path.resolve(here, '../../app');
const appSrc = process.env.REASSAY_APP_SRC ?? path.join(appRoot, 'src');

/** Resolve from the app's install, so app code and test code share one copy. */
const appRequire = createRequire(path.join(appRoot, 'package.json'));

/** The package root directory for an id resolved from the app, if installed. */
function pkgDir(id: string): string | undefined {
  try {
    const pkgJson = appRequire.resolve(`${id}/package.json`);
    return path.dirname(pkgJson);
  } catch {
    return undefined;
  }
}

/**
 * Everything that must be a singleton in the module graph. Each is a package the
 * app imports and the test harness also touches, directly or transitively.
 */
const SINGLETONS = [
  'react',
  'react-dom',
  'react-router-dom',
  'react-router',
  'zustand',
  '@tanstack/react-query',
  '@tanstack/query-core',
  '@tanstack/react-virtual',
  'scheduler',
];

const alias: Array<{ find: string | RegExp; replacement: string }> = [];
for (const id of SINGLETONS) {
  const dir = pkgDir(id);
  if (!dir) continue;
  // Alias to the package *entry file*, not the directory: a directory alias makes
  // rollup resolve `zustand/vanilla` inside the aliased package against the suite
  // root, which has no such subpath. Resolving the entry keeps Node's own
  // package-exports map in charge of subpaths.
  if (id === 'react') {
    alias.push({ find: /^react$/, replacement: appRequire.resolve('react') });
  } else if (id === 'react-dom') {
    alias.push({ find: /^react-dom$/, replacement: appRequire.resolve('react-dom') });
  } else if (id === 'zustand') {
    // zustand's entry re-exports `zustand/vanilla` and `zustand/react`; those
    // subpaths must resolve from the app's install too.
    alias.push({ find: /^zustand$/, replacement: appRequire.resolve('zustand') });
    alias.push({ find: /^zustand\/vanilla$/, replacement: appRequire.resolve('zustand/vanilla') });
    alias.push({ find: /^zustand\/react$/, replacement: appRequire.resolve('zustand/react') });
  } else {
    alias.push({ find: new RegExp(`^${id.replace(/[/\\]/g, '\\/')}$`), replacement: appRequire.resolve(id) });
  }
}

// React's JSX + client subpaths must follow the same copy as the bare specifier.
const reactDir = pkgDir('react');
const reactDomDir = pkgDir('react-dom');
if (reactDir) {
  alias.push({ find: /^react\/jsx-runtime$/, replacement: path.join(reactDir, 'jsx-runtime.js') });
  alias.push({ find: /^react\/jsx-dev-runtime$/, replacement: path.join(reactDir, 'jsx-dev-runtime.js') });
}
if (reactDomDir) {
  alias.push({ find: /^react-dom\/client$/, replacement: path.join(reactDomDir, 'client.js') });
}

/* ------------------------------------------------------------------ */
/* Path alias                                                          */
/* ------------------------------------------------------------------ */

/** Test-only surface components (not in `app/src`). More specific than `@/`. */
alias.push({ find: /^@\/testSurface$/, replacement: path.join(here, 'testSurface.tsx') });

/** Last, and anchored: only `@/...` maps into the app source. */
alias.push({ find: /^@\//, replacement: `${appSrc}/` });

/**
 * The harness (`@testing-library/*`, `fast-check`) must ALSO come from the app's
 * install, because `@testing-library/react` holds the renderer that mounts the
 * tree: if it lives in the suite's `node_modules` it will `require` the suite's
 * `react-dom`, and the components it renders use the app's — two renderers, one
 * dispatcher, every hook null.
 *
 * These are resolved from the app root, where they were installed for the test
 * run (`npm install --no-save`). When they are absent the suite's own copies are
 * used, and the React singletons above still point at whichever copy is present.
 */
const HARNESS_PACKAGES = [
  '@testing-library/react',
  '@testing-library/dom',
  '@testing-library/user-event',
  '@testing-library/jest-dom',
  'fast-check',
];
for (const id of HARNESS_PACKAGES) {
  const fromApp = pkgDir(id);
  if (fromApp) alias.push({ find: new RegExp(`^${id.replace(/[/\\]/g, '\\/')}$`), replacement: appRequire.resolve(id) });
}

export default defineConfig({
  plugins: [react()],
  resolve: {
    alias,
    dedupe: SINGLETONS,
  },
  test: {
    root: here,
    environment: 'jsdom',
    globals: true,
    css: false,
    restoreMocks: true,
    clearMocks: true,
    retry: 0,
    forbidOnly: true,
    fileParallelism: false,
    maxWorkers: 1,
    minWorkers: 1,
    dangerouslyIgnoreUnhandledErrors: false,
    setupFiles: ['./setupTests.ts'],
    include: ['**/*.test.{ts,tsx}'],
    exclude: ['node_modules/**', 'dist/**', '.stryker-tmp/**'],
    testTimeout: 15_000,
    hookTimeout: 15_000,
    server: {
      deps: {
        // Must be INLINED: externalized deps are loaded by Node and resolve their
        // own `react`, bypassing `resolve.alias` and creating a second dispatcher.
        inline: [
          /@pierre\//,
          /dockview/,
          /zustand/,
          /@tanstack\//,
          /@radix-ui\//,
          /use-sync-external-store/,
          /react-router/,
        ],
      },
    },
  },
});
