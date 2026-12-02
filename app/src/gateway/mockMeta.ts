/**
 * In-memory `meta_*` store for `MockGateway` (`api_contract.md` §1.6).
 */

import { BASE_WALL_MS } from './fixtures/clock';
import { WP_ID } from './fixtures/ids';
import type {
  MetaAppConnectorRow,
  MetaAppConnectorUpsertArgs,
  MetaEndpointRow,
  MetaEndpointUpsertArgs,
  MetaPresetRow,
  MetaPresetUpsertArgs,
  MetaRootRow,
  MetaRootsAddArgs,
  MetaRootsRemoveArgs,
  MetaWorkspaceCreateArgs,
  MetaWorkspaceRow,
} from './metaTypes';
import { GatewayError } from './errors';

export interface MetaStore {
  workspaces: MetaWorkspaceRow[];
  roots: MetaRootRow[];
  presets: MetaPresetRow[];
  endpoints: MetaEndpointRow[];
  appConnectors: MetaAppConnectorRow[];
}

export function buildMetaStore(): MetaStore {
  return {
    workspaces: [
      {
        wp_id: WP_ID,
        name: 'harbor',
        workspace_kind: 'standard',
        is_private: 1,
        boxfile_toml: '[sandbox]\nname = "harbor"\n',
        created_hlc_wall_ms: BASE_WALL_MS - 86_400_000,
        created_hlc_counter: 0,
      },
    ],
    roots: [
      {
        wp_id: WP_ID,
        mount_path: 'harbor/fs_1',
        host_path: 'D:/example/harbor/fs_1',
        mount_mode: 'live',
        last_synced_snap_id: 'snap_0020',
      },
      {
        wp_id: WP_ID,
        mount_path: 'harbor/fs_2',
        host_path: 'D:/example/harbor/fs_2',
        mount_mode: 'live',
      },
    ],
    presets: [
      {
        preset_id: 'preset_default',
        name: 'default',
        system_prompt: 'You are the ReAssay agent.',
        tool_defs_json: '[]',
        edit_lowering_adapter: 'verbatim_replace',
        created_at_ms: BASE_WALL_MS - 86_400_000,
      },
    ],
    endpoints: [
      {
        endpoint_id: 'deepseek-official',
        wire_protocol: 'openai_chat',
        base_url: 'https://api.deepseek.com/v1',
        data_tier: 'private_approved',
        secret_ref: 'deepseek_api',
        enabled: 1,
      },
      {
        endpoint_id: 'ollama-local',
        wire_protocol: 'openai_chat',
        base_url: 'http://127.0.0.1:11434/v1',
        data_tier: 'local_only',
        enabled: 1,
      },
    ],
    appConnectors: [
      {
        app_id: 'local-docs',
        app_kind: 'mcp',
        data_tier: 'local_only',
        access_mode: 'read_only',
        config_json: '{}',
        enabled: 1,
      },
    ],
  };
}

export function listWorkspaces(store: MetaStore) {
  return { items: store.workspaces.map((row) => ({ ...row })), has_more: false };
}

export function createWorkspace(store: MetaStore, args: MetaWorkspaceCreateArgs, nowMs: number) {
  if (store.workspaces.some((row) => row.name === args.name)) {
    throw new GatewayError('ErrMountPathCollision', { name: args.name });
  }
  const row: MetaWorkspaceRow = {
    wp_id: crypto.randomUUID(),
    name: args.name,
    workspace_kind: args.workspace_kind ?? 'standard',
    is_private: args.is_private ?? 1,
    boxfile_toml: args.boxfile_toml,
    created_hlc_wall_ms: nowMs,
    created_hlc_counter: 0,
  };
  store.workspaces.push(row);
  return row;
}

export function listRoots(store: MetaStore, wpId: string) {
  const items = store.roots.filter((row) => row.wp_id === wpId).map((row) => ({ ...row }));
  return { items, has_more: false };
}

export function addRoot(store: MetaStore, args: MetaRootsAddArgs) {
  if (!store.workspaces.some((row) => row.wp_id === args.wp_id)) {
    throw new GatewayError('ErrUnknownWorkspace', { wp_id: args.wp_id });
  }
  if (store.roots.some((row) => row.wp_id === args.wp_id && row.mount_path === args.mount_path)) {
    throw new GatewayError('ErrMountPathCollision', { mount_path: args.mount_path });
  }
  const row: MetaRootRow = {
    wp_id: args.wp_id,
    mount_path: args.mount_path,
    host_path: args.host_path,
    mount_mode: args.mount_mode ?? 'live',
  };
  store.roots.push(row);
  return row;
}

export function removeRoot(store: MetaStore, args: MetaRootsRemoveArgs) {
  const index = store.roots.findIndex(
    (row) => row.wp_id === args.wp_id && row.mount_path === args.mount_path,
  );
  if (index < 0) throw new GatewayError('ErrNotFound', { mount_path: args.mount_path });
  store.roots.splice(index, 1);
  return { removed: true as const };
}

export function listPresets(store: MetaStore) {
  return { items: store.presets.map((row) => ({ ...row })), has_more: false };
}

export function upsertPreset(store: MetaStore, args: MetaPresetUpsertArgs, nowMs: number) {
  const preset_id = args.preset_id ?? `preset_${crypto.randomUUID().slice(0, 8)}`;
  const row: MetaPresetRow = {
    preset_id,
    name: args.name,
    system_prompt: args.system_prompt,
    tool_defs_json: args.tool_defs_json,
    edit_lowering_adapter: args.edit_lowering_adapter,
    created_at_ms: nowMs,
  };
  store.presets.push(row);
  return row;
}

export function listEndpoints(store: MetaStore) {
  return { items: store.endpoints.map((row) => ({ ...row })), has_more: false };
}

export function upsertEndpoint(store: MetaStore, args: MetaEndpointUpsertArgs) {
  const index = store.endpoints.findIndex((row) => row.endpoint_id === args.endpoint_id);
  if (index >= 0) store.endpoints[index] = { ...args };
  else store.endpoints.push({ ...args });
  return { ...args };
}

export function listAppConnectors(store: MetaStore) {
  return { items: store.appConnectors.map((row) => ({ ...row })), has_more: false };
}

export function upsertAppConnector(store: MetaStore, args: MetaAppConnectorUpsertArgs) {
  const index = store.appConnectors.findIndex((row) => row.app_id === args.app_id);
  if (index >= 0) store.appConnectors[index] = { ...args };
  else store.appConnectors.push({ ...args });
  return { ...args };
}
