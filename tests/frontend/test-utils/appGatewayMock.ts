/**
 * Gateway-boundary harness for the *real* app modules.
 *
 * The app constructs its own client inside `GatewayProvider`
 * (`app/src/state/gateway.tsx`). Tests must not depend on that fixture content,
 * so the client is swapped at the `useGateway` seam instead of re-implementing the
 * provider. Everything else in the module — `GatewayProvider`, `useSnapQuery`,
 * `headKey`, the singleton `queryClient` — is passed through untouched, so the
 * real §5.2 caching rules still execute.
 *
 * ## Usage
 *
 * Vitest hoists `vi.mock` above imports, so the factory must not read anything at
 * creation time. It closes over `gatewayHolder` and reads it when `useGateway()`
 * is finally *called* during render:
 *
 * ```ts
 * import { gatewayHolder } from '../test-utils/appGatewayMock';
 *
 * vi.mock('@/state/gateway', async () => {
 *   const actual = await vi.importActual<Record<string, unknown>>('@/state/gateway');
 *   return { ...actual, useGateway: () => gatewayHolder.client, useGatewayMode: () => 'mock' };
 * });
 * ```
 *
 * then in each test: `gatewayHolder.client = harness.client`.
 *
 * This is the single file that knows *how* the client is injected. If the app
 * later adds a `client` prop to `GatewayProvider`, only this file changes.
 */
import type { TestGatewayClient } from './mockGateway';

export interface GatewayHolder {
  client: TestGatewayClient;
}

/**
 * Mutable holder read lazily by the mocked `useGateway`. Initialised with a
 * throwing client so a test that forgets to set it fails loudly rather than
 * silently hitting the app's built-in mock fixtures.
 */
export const gatewayHolder: GatewayHolder = {
  client: new Proxy({} as TestGatewayClient, {
    get(_target, prop) {
      throw new Error(
        `gatewayHolder.client was not set before render (read "${String(prop)}"). ` +
          'Assign it in beforeEach: gatewayHolder.client = harness.client',
      );
    },
  }),
};

/** Point the mocked seam at a harness client. Call before `render`. */
export function useHarness(harness: { client: TestGatewayClient }): void {
  gatewayHolder.client = harness.client;
}
