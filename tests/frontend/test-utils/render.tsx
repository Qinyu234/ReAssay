/**
 * Render helpers. Every UI test goes through here so the provider stack is
 * identical: the app's real `queryClient` (so §5.2 caching rules execute),
 * the app's router, and a mocked `useGateway` pointing at the test harness.
 *
 * The mock is installed by `test-utils/appGatewayMock.ts`; components must be
 * imported *after* it, which is why suites use the `withGatewayMock` pattern.
 */
import type { ReactElement } from 'react';
import { QueryClientProvider } from '@tanstack/react-query';
import { render, type RenderResult } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import { queryClient } from '@/state/gateway';
import type { TestGatewayClient } from './mockGateway';

export interface RenderOptions {
  route?: string;
}

/**
 * Renders inside the app's real QueryClientProvider (the same `queryClient`
 * instance the app uses, reset between tests) and a MemoryRouter.
 */
export function renderWithGateway(ui: ReactElement, _client: TestGatewayClient, opts: RenderOptions = {}): RenderResult {
  // Each render starts from an empty cache so snapshot-keyed refetch counts are
  // attributable to the test rather than to a previous test's entries.
  queryClient.clear();
  return render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter initialEntries={[opts.route ?? '/']}>{ui}</MemoryRouter>
    </QueryClientProvider>,
  );
}

/** The app's singleton cache, for tests that assert cache state directly. */
export { queryClient };
