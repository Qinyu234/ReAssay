import { beforeEach, describe, expect, it } from 'vitest';
import type { Hlc } from '@/gateway/types';
import { useDriftStore } from '@/state/drift';

const HLC: Hlc = { wall_ms: 1_700_000_000_100, counter: 7 };

describe('useDriftStore', () => {
  beforeEach(() => {
    useDriftStore.setState({ banner: null });
  });

  it('starts with no banner', () => {
    expect(useDriftStore.getState().banner).toBeNull();
  });

  it('noteReconciled sets banner from drift.reconciled payload', () => {
    useDriftStore.getState().noteReconciled('wp_alpha', HLC);

    expect(useDriftStore.getState().banner).toEqual({ wp_id: 'wp_alpha', hlc: HLC });
  });

  it('noteReconciled replaces an existing banner', () => {
    const next: Hlc = { wall_ms: HLC.wall_ms + 50, counter: 0 };
    useDriftStore.getState().noteReconciled('wp_one', HLC);
    useDriftStore.getState().noteReconciled('wp_two', next);

    expect(useDriftStore.getState().banner).toEqual({ wp_id: 'wp_two', hlc: next });
  });

  it('dismiss clears the banner', () => {
    useDriftStore.getState().noteReconciled('wp_alpha', HLC);
    useDriftStore.getState().dismiss();

    expect(useDriftStore.getState().banner).toBeNull();
  });

  it('dismiss is a no-op when banner is already null', () => {
    useDriftStore.getState().dismiss();
    expect(useDriftStore.getState().banner).toBeNull();
  });
});