import { asApiError, hasToken, request } from "./api.js";
import { decodeConfiguration } from "./decode_config.js";
import { decodeProject, decodeWorkspace, items } from "./decode.js";
import { decodeSession } from "./decode_session.js";
import { failed, loaded, loading, setConnection, setError, setStatus, state } from "./state.js";
import type { Configuration, LoadResult, Project, Session, Workspace } from "./globals.js";

export interface CatalogResults {
  workspaces: LoadResult<Workspace[]>;
  projects: LoadResult<Project[]>;
  configurations: LoadResult<Configuration[]>;
  sessions: LoadResult<Session[]>;
}

async function load<T>(previous: LoadResult<T>, path: string, decoder: (value: unknown) => T): Promise<LoadResult<T>> {
  try {
    return loaded(await request(path, {}, decoder));
  } catch (cause) {
    return failed(previous, asApiError(cause));
  }
}

export async function loadCatalog(onLoading: () => void): Promise<CatalogResults | null> {
  if (!hasToken()) {
    setConnection("OFFLINE");
    setError("The local token is unavailable. Reload this page from the local server; existing records were preserved.", "unauthorized");
    setStatus("Live records unavailable.");
    return null;
  }
  const generation = ++state.reloadGeneration;
  const previous: CatalogResults = {
    workspaces: state.workspaces,
    projects: state.projects,
    configurations: state.configurations,
    sessions: state.sessions
  };
  state.workspaces = loading(previous.workspaces.value);
  state.projects = loading(previous.projects.value);
  state.configurations = loading(previous.configurations.value);
  state.sessions = loading(previous.sessions.value);
  setStatus("Loading authoritative records from the local kernel.");
  onLoading();
  const [workspaces, projects, configurations, sessions] = await Promise.all([
    load(previous.workspaces, "/api/workspaces", (value) => items(value, decodeWorkspace)),
    load(previous.projects, "/api/projects", (value) => items(value, decodeProject)),
    load(previous.configurations, "/api/configurations", (value) => items(value, decodeConfiguration)),
    load(previous.sessions, "/api/sessions", (value) => items(value, decodeSession))
  ]);
  if (generation !== state.reloadGeneration) {
    return null;
  }
  const results: CatalogResults = { workspaces, projects, configurations, sessions };
  state.workspaces = results.workspaces;
  state.projects = results.projects;
  state.configurations = results.configurations;
  state.sessions = results.sessions;
  state.initialized = true;
  return results;
}
