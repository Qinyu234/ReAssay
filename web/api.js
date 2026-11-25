import { state } from "./state.js";
import { notify, select } from "./dom.js";
export async function request(path) {
  const response = await fetch(path, {
    headers: { Accept: "application/json" },
  });
  if (!response.ok) {
    let message = `Request failed with status ${response.status}`;
    try {
      const body = await response.json();
      if (body.error) message = body.error;
    } catch {
      message = response.statusText || message;
    }
    throw new Error(message);
  }
  return response.json();
}
export async function loadFile(path, onChange) {
  const token = ++state.fileRequest;
  select("#file-path").textContent = path;
  try {
    const file = await request(`/api/file?path=${encodeURIComponent(path)}`);
    if (token !== state.fileRequest) return;
    state.file = file;
    state.workspace.activePath = path;
    state.comparison = null;
    select("#comparison").hidden = true;
    onChange();
  } catch (error) {
    if (token === state.fileRequest) notify(error.message);
  }
}
