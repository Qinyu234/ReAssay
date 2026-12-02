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
