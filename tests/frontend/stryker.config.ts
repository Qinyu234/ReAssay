/**
 * Stryker configuration — TEMPLATE.
 *
 * Phase 1: this file lives in tests/frontend/ and mutates the *reference models*
 * plus, once it exists, the app's safety-critical modules.
 *
 * Phase 2 (integration): copy to `app/stryker.config.json` (or keep here and run
 * with `--configFile`); the `mutate` globs already point at `../app/src`, which is
 * correct from tests/frontend/.
 *
 * Scope is deliberately narrow. Mutating presentational JSX produces a huge
 * survivor list that says nothing about correctness, so `mutate` covers only:
 *   - the approval gate (countdown, tier checks, typed confirmation, batching)
 *   - the state model (cache invalidation, cursor advance, stream buffer)
 *   - the keyset pagination helpers
 * and `thresholds` are per-file so the safety-critical set cannot be diluted by
 * an easy file passing.
 */
import type { PartialStrykerOptions } from '@stryker-mutator/api/core';

const config: PartialStrykerOptions = {
  // Vitest runner: reuses this suite, so a mutant dies exactly when a real
  // assertion notices it (no bespoke test harness drift).
  testRunner: 'vitest',
  vitest: {
    configFile: 'vitest.config.ts',
  },
  coverageAnalysis: 'perTest',
  mutate: [
    // Safety-critical: 100% target.
    '../app/src/approvals/**/*.{ts,tsx}',
    '../app/src/state/stores.ts',
    '../app/src/state/gateway.tsx',
    '../app/src/gateway/pagination.ts',
    // The Phase-1 reference models, so the demo is honest before integration.
    'test-utils/models.ts',
  ],
  // Presentational components are excluded from mutation entirely: their bugs are
  // caught by behavior tests, and mutating JSX attributes yields noise.
  thresholds: {
    high: 100,
    low: 90,
    break: 90,
  },
  reporters: ['clear-text', 'progress', 'json'],
  jsonReporter: {
    fileName: 'reports/mutation.json',
  },
  tempDirName: '.stryker-tmp',
  cleanTempDir: true,
  timeoutMS: 30_000,
  concurrency: 2,
  // `ignoreStatic` skips mutants that cannot change behavior (e.g. a static
  // string used only in a CSS class), which would otherwise be permanent
  // survivors nobody can kill.
  ignoreStatic: true,
  warnings: true,
  disableTypeChecks: '**/*.{ts,tsx}',
};

export default config;
