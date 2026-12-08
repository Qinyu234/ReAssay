import { describe, expect, it } from 'vitest';
import { MockGateway } from './MockGateway';
import { GatewayError } from './errors';

function make(): MockGateway {
  return new MockGateway({ now: () => 1_700_000_000_000 });
}

describe('MockGateway contract', () => {
  it('handshake reports mock mode and an admin token', async () => {
    const gw = make();
    const hs = await gw.handshake();
    expect(hs.mode).toBe('mock');
    expect(hs.admin_token.length).toBeGreaterThan(0);
    expect(hs.wp_ids.length).toBeGreaterThan(0);
  });

  it('defaultContext returns a workspace, branch, snap, hlc', async () => {
    const ctx = await make().defaultContext();
    expect(ctx.wp_id).toBeTruthy();
    expect(ctx.branch_id).toBeTruthy();
    expect(ctx.snap_id).toBeTruthy();
    expect(typeof ctx.hlc.wall_ms).toBe('number');
  });

  it('lists a concrete file tree and reads base64 file contents', async () => {
    const gw = make();
    const ctx = await gw.defaultContext();
    const page = await gw['tree.list']({
      wp_id: ctx.wp_id,
      base_snap_id: ctx.snap_id,
      dir_path: '',
      limit: 50,
    });
    expect(page.items.some((i) => i.kind === 'file' && i.name === 'README.md')).toBe(true);
    expect(page.items.some((i) => i.kind === 'dir' && i.name === 'src')).toBe(true);
    const file = await gw.fs_cat({ path: 'README.md', base_snap_id: ctx.snap_id });
    expect(atob(file.content_base64)).toContain('Demo Workspace');
    expect(file.truncated).toBe(false);
  });

  it('history.query returns ordered tx rows with pinned field names', async () => {
    const gw = make();
    const ctx = await gw.defaultContext();
    const page = await gw['history.query']({ wp_id: ctx.wp_id, branch_id: ctx.branch_id, limit: 200 });
    expect(page.items.length).toBeGreaterThan(0);
    const seqs = page.items.map((r) => r.tx_seq);
    expect([...seqs].sort((a, b) => a - b)).toEqual(seqs);
    expect(page.items[0]).toHaveProperty('changed_path_count');
    expect(Array.isArray(page.items[0]?.invocation_ids)).toBe(true);
  });

  it('history.diff reports changed paths between snaps', async () => {
    const gw = make();
    const ctx = await gw.defaultContext();
    const diff = await gw['history.diff']({
      object: { kind: 'workspace', ref: ctx.snap_id },
      a: { snap_id: 'snap_0003' },
      b: { snap_id: ctx.snap_id },
    });
    expect(diff.changed_paths.some((c) => c.path === 'src/main.ts' && c.kind === 'modified')).toBe(
      true,
    );
  });

  it('unknown snapshot is ErrUnknownSnapshot', async () => {
    const err = await make()
      .fs_cat({ path: 'README.md', base_snap_id: 'nope' })
      .catch((e: unknown) => e);
    expect(err).toBeInstanceOf(GatewayError);
    expect((err as GatewayError).err).toBe('ErrUnknownSnapshot');
  });

  it('context.append adds a user event and notifies subscribers', async () => {
    const gw = make();
    const seen: string[] = [];
    gw.subscribe('*', (n) => seen.push(n.event));
    const { seq } = await gw['context.append']({
      context_id: 'ctx_s_01',
      role: 'user',
      text: 'hello',
      principal_token: 'x',
    });
    expect(seq).toBeGreaterThan(0);
    expect(seen).toContain('context.event_appended');
    const page = await gw['context.read']({ context_id: 'ctx_s_01', limit: 200 });
    expect(
      page.items.some((e) => e.blocks.some((b) => b.kind === 'text' && b.text === 'hello')),
    ).toBe(true);
  });

  it('context.send schedules a streamed reply', async () => {
    const gw = make();
    const deltas: string[] = [];
    gw.subscribe('*', (n) => {
      if (n.event === 'stream.delta') deltas.push(n.delta);
    });
    const res = await gw['context.send']({
      context_id: 'ctx_s_01',
      idempotency_key: 'k1',
      principal_token: 'x',
    });
    expect(res.status).toBe('IN_FLIGHT');
    await new Promise((r) => setTimeout(r, 1200));
    expect(deltas.join('').length).toBeGreaterThan(0);
    gw.dispose();
  });

  it('approval.decide allows a tier-1 ticket', async () => {
    const gw = make();
    const page = await gw['approval.list']({ status: 'pending', limit: 200 });
    const ticket = page.items.find((t) => t.tier === 1);
    expect(ticket).toBeDefined();
    const result = await gw['approval.decide']({
      ticket_id: ticket?.ticket_id ?? '',
      decision: 'allow_once',
    });
    expect(result.status).toBe('approved');
  });

  it('tier-3 ticket requires typed confirmation', async () => {
    const gw = make();
    const page = await gw['approval.list']({ status: 'pending', limit: 200 });
    const ticket = page.items.find((t) => t.tier === 3);
    expect(ticket).toBeDefined();
    const err = await gw['approval.decide']({
      ticket_id: ticket?.ticket_id ?? '',
      decision: 'allow_once',
      typed_confirmation: 'wrong',
    }).catch((e: unknown) => e);
    expect((err as GatewayError).err).toBe('ErrConfirmationMismatch');
    const ok = await gw['approval.decide']({
      ticket_id: ticket?.ticket_id ?? '',
      decision: 'allow_once',
      typed_confirmation: ticket?.args_human ?? '',
    });
    expect(ok.status).toBe('approved');
  });

  it('meta workspace listing works', async () => {
    const gw = make();
    const page = await gw['meta.workspaces.list']();
    expect(page.items.length).toBeGreaterThan(0);
  });
});
