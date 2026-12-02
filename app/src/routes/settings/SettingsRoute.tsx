/**
 * `/settings` — minimal `meta_*` admin forms (`frontend.md` §3, §9).
 */

import * as Tabs from '@radix-ui/react-tabs';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useCallback, useEffect, useState, type FormEvent } from 'react';
import type {
  MetaAppConnectorUpsertArgs,
  MetaEndpointUpsertArgs,
  MetaPresetUpsertArgs,
  MetaRootsAddArgs,
  MetaWorkspaceCreateArgs,
} from '../../gateway/metaTypes';
import { isGatewayError } from '../../gateway/errors';
import { RailIcon } from '../../shell/RailIcons';
import { StatusBar } from '../../shell/StatusBar';
import { useGateway } from '../../state/gateway';
import { useCursorStore } from '../../state/stores';
import { currentMode, setTheme, type ThemeMode } from '../../theme/tokens';

export function SettingsRoute() {
  const gateway = useGateway();
  const wpId = useCursorStore((s) => s.wp_id);
  const qc = useQueryClient();
  const [flash, setFlash] = useState<string | undefined>();
  const [themeMode, setThemeMode] = useState<ThemeMode>(() => currentMode());

  useEffect(() => {
    const sync = () => setThemeMode(currentMode());
    const obs = new MutationObserver(sync);
    obs.observe(document.documentElement, { attributes: true, attributeFilter: ['data-theme'] });
    return () => obs.disconnect();
  }, []);

  const onPickTheme = useCallback((mode: ThemeMode) => {
    setTheme(mode);
    setThemeMode(mode);
  }, []);

  const workspaces = useQuery({
    queryKey: ['meta', 'workspaces'],
    queryFn: () => gateway['meta.workspaces.list'](),
  });
  const roots = useQuery({
    queryKey: ['meta', 'roots', wpId],
    queryFn: () => gateway['meta.roots.list']({ wp_id: wpId }),
    enabled: Boolean(wpId),
  });
  const presets = useQuery({
    queryKey: ['meta', 'presets'],
    queryFn: () => gateway['meta.presets.list'](),
  });
  const endpoints = useQuery({
    queryKey: ['meta', 'endpoints'],
    queryFn: () => gateway['meta.endpoints.list'](),
  });
  const connectors = useQuery({
    queryKey: ['meta', 'app_connectors'],
    queryFn: () => gateway['meta.app_connectors.list'](),
  });

  const invalidateMeta = () => {
    void qc.invalidateQueries({ queryKey: ['meta'] });
  };

  const onError = (err: unknown) => {
    setFlash(isGatewayError(err) ? err.humanMessage : 'Save failed.');
  };

  const createWorkspace = useMutation({
    mutationFn: (args: MetaWorkspaceCreateArgs) => gateway['meta.workspaces.create'](args),
    onSuccess: () => {
      setFlash('Workspace created.');
      invalidateMeta();
    },
    onError,
  });

  const addRoot = useMutation({
    mutationFn: (args: MetaRootsAddArgs) => gateway['meta.roots.add'](args),
    onSuccess: () => {
      setFlash('Mount root added.');
      invalidateMeta();
    },
    onError,
  });

  const removeRoot = useMutation({
    mutationFn: (mount_path: string) => gateway['meta.roots.remove']({ wp_id: wpId, mount_path }),
    onSuccess: () => {
      setFlash('Mount root removed.');
      invalidateMeta();
    },
    onError,
  });

  const upsertPreset = useMutation({
    mutationFn: (args: MetaPresetUpsertArgs) => gateway['meta.presets.upsert'](args),
    onSuccess: () => {
      setFlash('Preset version minted (append-only).');
      invalidateMeta();
    },
    onError,
  });

  const upsertEndpoint = useMutation({
    mutationFn: (args: MetaEndpointUpsertArgs) => gateway['meta.endpoints.upsert'](args),
    onSuccess: () => {
      setFlash('Endpoint saved.');
      invalidateMeta();
    },
    onError,
  });

  const upsertConnector = useMutation({
    mutationFn: (args: MetaAppConnectorUpsertArgs) => gateway['meta.app_connectors.upsert'](args),
    onSuccess: () => {
      setFlash('App connector saved.');
      invalidateMeta();
    },
    onError,
  });

  return (
    <div style={{ display: 'flex', flexDirection: 'column', height: '100%', minHeight: 0 }}>
      <div className="route-toolbar">
        <RailIcon name="settings" size={14} />
        Settings
        <span className="dim">·</span>
        <span className="mono dim">meta_* admin · admin token required</span>
        {flash ? (
          <>
            <span className="dim">·</span>
            <span className="chip">{flash}</span>
          </>
        ) : null}
      </div>

      <div className="settings-body panel__body">
        <Tabs.Root className="settings-tabs" defaultValue="appearance">
          <Tabs.List className="settings-tabs__list" aria-label="Settings">
            <Tabs.Trigger className="settings-tabs__trigger" value="appearance">
              Appearance
            </Tabs.Trigger>
            <Tabs.Trigger className="settings-tabs__trigger" value="workspaces">
              Workspaces
            </Tabs.Trigger>
            <Tabs.Trigger className="settings-tabs__trigger" value="roots">
              Roots
            </Tabs.Trigger>
            <Tabs.Trigger className="settings-tabs__trigger" value="presets">
              Presets
            </Tabs.Trigger>
            <Tabs.Trigger className="settings-tabs__trigger" value="endpoints">
              Endpoints
            </Tabs.Trigger>
            <Tabs.Trigger className="settings-tabs__trigger" value="connectors">
              App connectors
            </Tabs.Trigger>
          </Tabs.List>

          <Tabs.Content className="settings-tabs__panel" value="appearance">
            <p className="settings-hint muted">
              Light is the product default. Dark is Mini Motorways asphalt — flat map, vivid lanes —
              not Nord mud. Same contrast budget either way.
            </p>
            <div className="settings-theme-row" role="group" aria-label="Color theme">
              <button
                type="button"
                className={
                  'btn btn--sm settings-theme-btn' +
                  (themeMode === 'light' ? ' settings-theme-btn--active' : '')
                }
                onClick={() => onPickTheme('light')}
                aria-pressed={themeMode === 'light'}
              >
                <RailIcon name="sun" size={14} />
                Light
              </button>
              <button
                type="button"
                className={
                  'btn btn--sm settings-theme-btn' +
                  (themeMode === 'dark' ? ' settings-theme-btn--active' : '')
                }
                onClick={() => onPickTheme('dark')}
                aria-pressed={themeMode === 'dark'}
              >
                <RailIcon name="moon" size={14} />
                Dark
              </button>
            </div>
            <p className="settings-hint muted">
              Also toggles from the status-bar corner (IDE habit).
            </p>
          </Tabs.Content>

          <Tabs.Content className="settings-tabs__panel" value="workspaces">
            <MetaTable
              columns={['wp_id', 'name', 'workspace_kind', 'is_private']}
              rows={workspaces.data?.items ?? []}
            />
            <form
              className="settings-form"
              onSubmit={(event: FormEvent<HTMLFormElement>) => {
                event.preventDefault();
                const fd = new FormData(event.currentTarget);
                createWorkspace.mutate({
                  name: String(fd.get('name') ?? ''),
                  boxfile_toml: String(fd.get('boxfile_toml') ?? '[sandbox]\n'),
                  workspace_kind: (fd.get('workspace_kind') as 'standard') || 'standard',
                  is_private: Number(fd.get('is_private')) === 0 ? 0 : 1,
                });
                event.currentTarget.reset();
              }}
            >
              <SettingsField label="name" name="name" required />
              <SettingsField
                label="workspace_kind"
                name="workspace_kind"
                select={['standard', 'quarantine', 'skills']}
                defaultValue="standard"
              />
              <SettingsField
                label="is_private"
                name="is_private"
                select={['1', '0']}
                defaultValue="1"
              />
              <SettingsTextarea
                label="boxfile_toml"
                name="boxfile_toml"
                defaultValue="[sandbox]\n"
              />
              <button className="btn btn--sm" type="submit" disabled={createWorkspace.isPending}>
                Create workspace
              </button>
            </form>
          </Tabs.Content>

          <Tabs.Content className="settings-tabs__panel" value="roots">
            <p className="settings-hint muted">
              Roots for the active workspace <span className="mono">{wpId}</span> (
              <code>meta_workspace_roots</code>).
            </p>
            <MetaTable
              columns={['mount_path', 'host_path', 'mount_mode', 'last_synced_snap_id']}
              rows={roots.data?.items ?? []}
              onRemove={(row) => {
                if (row.mount_path) removeRoot.mutate(row.mount_path);
              }}
            />
            <form
              className="settings-form"
              onSubmit={(event: FormEvent<HTMLFormElement>) => {
                event.preventDefault();
                const fd = new FormData(event.currentTarget);
                addRoot.mutate({
                  wp_id: wpId,
                  mount_path: String(fd.get('mount_path') ?? ''),
                  host_path: String(fd.get('host_path') ?? ''),
                  mount_mode: (fd.get('mount_mode') as 'live') || 'live',
                });
                event.currentTarget.reset();
              }}
            >
              <SettingsField
                label="mount_path"
                name="mount_path"
                required
                placeholder="harbor/fs_3"
              />
              <SettingsField label="host_path" name="host_path" required placeholder="D:/…" />
              <SettingsField
                label="mount_mode"
                name="mount_mode"
                select={['live', 'copy']}
                defaultValue="live"
              />
              <button className="btn btn--sm" type="submit" disabled={!wpId || addRoot.isPending}>
                Add root
              </button>
            </form>
          </Tabs.Content>

          <Tabs.Content className="settings-tabs__panel" value="presets">
            <MetaTable
              columns={['preset_id', 'name', 'edit_lowering_adapter']}
              rows={presets.data?.items ?? []}
            />
            <form
              className="settings-form"
              onSubmit={(event: FormEvent<HTMLFormElement>) => {
                event.preventDefault();
                const fd = new FormData(event.currentTarget);
                upsertPreset.mutate({
                  name: String(fd.get('name') ?? ''),
                  system_prompt: String(fd.get('system_prompt') ?? ''),
                  tool_defs_json: String(fd.get('tool_defs_json') ?? '[]'),
                  edit_lowering_adapter: String(
                    fd.get('edit_lowering_adapter') ?? 'verbatim_replace',
                  ),
                });
                event.currentTarget.reset();
              }}
            >
              <SettingsField label="name" name="name" required />
              <SettingsField
                label="edit_lowering_adapter"
                name="edit_lowering_adapter"
                defaultValue="verbatim_replace"
              />
              <SettingsTextarea label="system_prompt" name="system_prompt" rows={3} />
              <SettingsTextarea
                label="tool_defs_json"
                name="tool_defs_json"
                defaultValue="[]"
                rows={4}
                mono
              />
              <button className="btn btn--sm" type="submit" disabled={upsertPreset.isPending}>
                Mint preset row
              </button>
            </form>
          </Tabs.Content>

          <Tabs.Content className="settings-tabs__panel" value="endpoints">
            <MetaTable
              columns={['endpoint_id', 'wire_protocol', 'data_tier', 'enabled', 'base_url']}
              rows={endpoints.data?.items ?? []}
            />
            <form
              className="settings-form"
              onSubmit={(event: FormEvent<HTMLFormElement>) => {
                event.preventDefault();
                const fd = new FormData(event.currentTarget);
                upsertEndpoint.mutate({
                  endpoint_id: String(fd.get('endpoint_id') ?? ''),
                  wire_protocol: String(
                    fd.get('wire_protocol') ?? 'openai_chat',
                  ) as MetaEndpointUpsertArgs['wire_protocol'],
                  base_url: String(fd.get('base_url') ?? ''),
                  data_tier: String(
                    fd.get('data_tier') ?? 'local_only',
                  ) as MetaEndpointUpsertArgs['data_tier'],
                  secret_ref: String(fd.get('secret_ref') ?? '') || undefined,
                  enabled: Number(fd.get('enabled')) === 0 ? 0 : 1,
                });
                event.currentTarget.reset();
              }}
            >
              <SettingsField label="endpoint_id" name="endpoint_id" required />
              <SettingsField
                label="wire_protocol"
                name="wire_protocol"
                select={[
                  'openai_chat',
                  'openai_responses',
                  'anthropic_messages',
                  'gemini_generate_content',
                  'custom_adapter',
                ]}
                defaultValue="openai_chat"
              />
              <SettingsField label="base_url" name="base_url" required />
              <SettingsField
                label="data_tier"
                name="data_tier"
                select={['local_only', 'private_approved', 'public_only']}
                defaultValue="local_only"
              />
              <SettingsField label="secret_ref" name="secret_ref" placeholder="keychain ref" />
              <SettingsField label="enabled" name="enabled" select={['1', '0']} defaultValue="1" />
              <button className="btn btn--sm" type="submit" disabled={upsertEndpoint.isPending}>
                Upsert endpoint
              </button>
            </form>
          </Tabs.Content>

          <Tabs.Content className="settings-tabs__panel" value="connectors">
            <MetaTable
              columns={['app_id', 'app_kind', 'data_tier', 'access_mode', 'enabled']}
              rows={connectors.data?.items ?? []}
            />
            <form
              className="settings-form"
              onSubmit={(event: FormEvent<HTMLFormElement>) => {
                event.preventDefault();
                const fd = new FormData(event.currentTarget);
                upsertConnector.mutate({
                  app_id: String(fd.get('app_id') ?? ''),
                  app_kind: String(
                    fd.get('app_kind') ?? 'mcp',
                  ) as MetaAppConnectorUpsertArgs['app_kind'],
                  data_tier: String(
                    fd.get('data_tier') ?? 'local_only',
                  ) as MetaAppConnectorUpsertArgs['data_tier'],
                  access_mode: String(
                    fd.get('access_mode') ?? 'read_only',
                  ) as MetaAppConnectorUpsertArgs['access_mode'],
                  config_json: String(fd.get('config_json') ?? '{}'),
                  secret_ref: String(fd.get('secret_ref') ?? '') || undefined,
                  enabled: Number(fd.get('enabled')) === 0 ? 0 : 1,
                });
                event.currentTarget.reset();
              }}
            >
              <SettingsField label="app_id" name="app_id" required />
              <SettingsField
                label="app_kind"
                name="app_kind"
                select={['browser_search', 'mcp', 'desktop_app', 'saas_api']}
                defaultValue="mcp"
              />
              <SettingsField
                label="data_tier"
                name="data_tier"
                select={['local_only', 'private_approved', 'public_only']}
                defaultValue="local_only"
              />
              <SettingsField
                label="access_mode"
                name="access_mode"
                select={['read_only', 'mutating']}
                defaultValue="read_only"
              />
              <SettingsTextarea
                label="config_json"
                name="config_json"
                defaultValue="{}"
                rows={3}
                mono
              />
              <SettingsField label="secret_ref" name="secret_ref" />
              <SettingsField label="enabled" name="enabled" select={['1', '0']} defaultValue="1" />
              <button className="btn btn--sm" type="submit" disabled={upsertConnector.isPending}>
                Upsert connector
              </button>
            </form>
          </Tabs.Content>
        </Tabs.Root>
      </div>

      <StatusBar detail="settings · meta_* · admin token in memory for this tab only" />
    </div>
  );
}

function MetaTable<T extends object>({
  columns,
  rows,
  onRemove,
}: {
  columns: string[];
  rows: T[];
  onRemove?: (row: T) => void;
}) {
  return (
    <table className="settings-table" style={{ marginBottom: 16 }}>
      <thead>
        <tr>
          {columns.map((col) => (
            <th key={col} className="settings-table__th mono">
              {col}
            </th>
          ))}
          {onRemove ? <th className="settings-table__th" /> : null}
        </tr>
      </thead>
      <tbody>
        {rows.map((row, index) => (
          <tr key={index}>
            {columns.map((col) => (
              <td key={col} className="settings-table__td mono">
                {formatCell((row as Record<string, unknown>)[col])}
              </td>
            ))}
            {onRemove ? (
              <td className="settings-table__td">
                <button
                  type="button"
                  className="btn btn--sm btn--ghost"
                  onClick={() => onRemove(row)}
                >
                  remove
                </button>
              </td>
            ) : null}
          </tr>
        ))}
        {rows.length === 0 ? (
          <tr>
            <td className="settings-table__td muted" colSpan={columns.length + (onRemove ? 1 : 0)}>
              No rows.
            </td>
          </tr>
        ) : null}
      </tbody>
    </table>
  );
}

function formatCell(value: unknown): string {
  if (value === undefined || value === null) return '—';
  return String(value);
}

function SettingsField({
  label,
  name,
  required,
  placeholder,
  defaultValue,
  select,
}: {
  label: string;
  name: string;
  required?: boolean;
  placeholder?: string;
  defaultValue?: string;
  select?: string[];
}) {
  return (
    <label className="settings-field">
      <span className="settings-field__label mono">{label}</span>
      {select ? (
        <select
          className="settings-field__control mono"
          name={name}
          defaultValue={defaultValue}
          required={required}
        >
          {select.map((option) => (
            <option key={option} value={option}>
              {option}
            </option>
          ))}
        </select>
      ) : (
        <input
          className="settings-field__control mono"
          name={name}
          required={required}
          placeholder={placeholder}
          defaultValue={defaultValue}
        />
      )}
    </label>
  );
}

function SettingsTextarea({
  label,
  name,
  rows = 4,
  defaultValue,
  mono,
}: {
  label: string;
  name: string;
  rows?: number;
  defaultValue?: string;
  mono?: boolean;
}) {
  return (
    <label className="settings-field">
      <span className="settings-field__label mono">{label}</span>
      <textarea
        className={`settings-field__control ${mono ? 'mono' : ''}`}
        name={name}
        rows={rows}
        defaultValue={defaultValue}
        style={mono ? { fontFamily: 'var(--font-mono)', fontSize: 'var(--fs-12)' } : undefined}
      />
    </label>
  );
}
