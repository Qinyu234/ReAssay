/**
 * Search face — one box, every content that ever existed.
 *
 * The question this answers (01 U-3): *give me a word, find it in everything
 * that has ever existed on this machine, and tell me when.* Results carry a
 * tick, a path and a snapshot, so a hit is a coordinate you can go back to,
 * not just a match.
 *
 * The index is a derived cache (`kernel/search.py`): if it is missing, results
 * are empty but nothing is lost — rebuild it and search again.
 */

import { Api, ApiError } from "../api.js";
import { esc, faceNav, inboxMarkup } from "../chrome.js";
import type { SearchHit, TaskRow } from "../types.js";

const api = new Api();
const root = document.querySelector("#root");
if (root === null) throw new Error("root missing");

let query = "";
let hits: SearchHit[] = [];
let tasks: TaskRow[] = [];
let status = "Type a word and press Enter.";
let busy = false;
let opened: { title: string; text: string } | null = null;
let inboxOpen = false;

function describe(error: unknown): string {
  if (error instanceof ApiError) return `${error.code}: ${error.message}`;
  return error instanceof Error ? error.message : String(error);
}

function when(seconds: number): string {
  return new Date(seconds * 1000).toISOString().replace("T", " ").slice(0, 16);
}

function paint(): void {
  root!.innerHTML = `
  <header class="top">
    <div class="brand">reassay</div>
    ${faceNav("search")}
    ${inboxMarkup(inboxOpen, tasks)}
    <div class="spacer"></div>
    <div class="status" id="status">${esc(status)}</div>
  </header>
  <main class="page">
    <form class="box" id="search-form">
      <input id="q" name="q" placeholder="find a word in everything that ever existed…"
             spellcheck="false" autocomplete="off" value="${esc(query)}">
      <button class="primary" type="submit">Search</button>
    </form>
    <p class="hint">Matches are against <strong>every stored version</strong>, not the
    file you have open. Each hit says which tick and which path it was seen at —
    deleted content is still findable, because deletion is a tombstone.</p>
    <section class="panel">
      <h2>Hits <span class="count">${hits.length}</span></h2>
      <table>
        <thead><tr><th>path</th><th>tick</th><th>snippet</th><th></th></tr></thead>
        <tbody>${hits.length === 0
          ? `<tr><td colspan="4" class="empty">${query === "" ? "Nothing searched yet." : "No hits."}</td></tr>`
          : hits.map(hitRow).join("")}</tbody>
      </table>
    </section>
    ${opened === null ? "" : `<section class="panel">
      <h2>${esc(opened.title)}</h2>
      <pre class="doc">${esc(opened.text)}</pre>
    </section>`}
  </main>`;
}

function hitRow(hit: SearchHit): string {
  return `<tr>
    <td><code>${esc(hit.path)}</code></td>
    <td><code>${hit.tick}</code></td>
    <td class="snip">${esc(hit.snippet.slice(0, 220))}</td>
    <td><button data-action="open" data-id="${esc(hit.snapshot)}" data-path="${esc(hit.path)}">Open</button></td>
  </tr>`;
}

async function run(text: string): Promise<void> {
  query = text.trim();
  if (query === "") {
    hits = [];
    status = "Type a word first.";
    paint();
    return;
  }
  busy = true;
  try {
    const found = await api.search(query, 30);
    hits = found.hits;
    status = `${found.count} hit(s) for “${query}”.`;
  } catch (error) {
    hits = [];
    status = describe(error);
  } finally {
    busy = false;
    paint();
  }
}

async function openHit(snapshot: string, path: string): Promise<void> {
  try {
    const text = await api.file(snapshot, path);
    opened = { title: `${path} @ ${snapshot.slice(0, 10)}`, text };
  } catch (error) {
    opened = { title: path, text: describe(error) };
  }
  paint();
}

root.addEventListener("submit", (event) => {
  event.preventDefault();
  const input = document.querySelector<HTMLInputElement>("#q");
  void run(input?.value ?? "");
});

root.addEventListener("click", (event) => {
  const button = (event.target as HTMLElement).closest<HTMLElement>("[data-action]");
  if (button?.dataset.action !== "open") return;
  const id = button.dataset.id ?? "";
  const path = button.dataset.path ?? "";
  void openHit(id, path);
});

async function boot(): Promise<void> {
  try {
    const view = await api.view(1);
    tasks = view.tasks;
  } catch {
    /* 任务面板是附带的，失败不影响检索 */
  }
  paint();
}

paint();
void boot();
