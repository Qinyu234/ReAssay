/**
 * `session.grant.get` fixture: three append-only grants, newest wins.
 *
 * Each row is one authority class from `frontend.md` §7.2 — Class 0 reads, Class 1
 * writes, Class 3 destructive — so the UI can show what a decision would *add*
 * rather than guessing from the op name.
 */

import type { GrantRow } from './types';
import { MOUNT_FS1, MOUNT_FS2 } from './fixtures';

export function buildGrants(): GrantRow[] {
  return [
    {
      grant_id: 'gr_0001',
      class: 0,
      wp_scopes: [`${MOUNT_FS1}/**`, `${MOUNT_FS2}/**`],
      net_domains: [],
      allowed_endpoints: ['deepseek-official'],
      allowed_apps: [],
    },
    {
      grant_id: 'gr_0002',
      class: 1,
      wp_scopes: [`${MOUNT_FS1}/internal/**`, `${MOUNT_FS1}/docs/**`],
      net_domains: [],
      allowed_endpoints: ['deepseek-official'],
      allowed_apps: [],
    },
    {
      grant_id: 'gr_0003',
      class: 3,
      wp_scopes: [`${MOUNT_FS1}/tmp/bench`],
      net_domains: ['proxy.golang.org'],
      allowed_endpoints: ['deepseek-official'],
      allowed_apps: ['go-proxy:read_only'],
    },
  ];
}
