import { createSeed } from "./fixtures.js";
import { renderPreview, renderSessionList, renderTickList, filteredTicks } from "./render.js";
import { createPreviewStore, fileAttachments } from "./store.js";
import type { PreviewStore, Provider, Effort, Priority } from "./types.js";

const rootElement = document.querySelector<HTMLElement>("#preview");
if (rootElement === null) throw new Error("preview root missing");
const root: HTMLElement = rootElement;

const store: PreviewStore = createPreviewStore(createSeed());

function paint(): void {
  root.innerHTML = renderPreview(store.getState());
  const scroll = document.querySelector<HTMLElement>("#chat-scroll");
  if (scroll !== null) {
    scroll.scrollTop = scroll.scrollHeight;
  }
}

function focusComposer(): void {
  window.setTimeout(() => {
    document.querySelector<HTMLTextAreaElement>("#composer-input")?.focus();
  }, 0);
}

function sendMessage(): void {
  const state = store.getState();
  const text = state.draft.trim();
  if (text === "") {
    document.querySelector<HTMLTextAreaElement>("#composer-input")?.focus();
    return;
  }
  const sessionId = state.sessionId;
  store.dispatch({ type: "send" });
  paint();
  focusComposer();
  window.setTimeout(() => {
    store.dispatch({
      type: "assistant-reply",
      sessionId,
      text: "Got it. This is a placeholder reply in the shell — once a model is wired in, answers stream here. Open Tasks on the right to see publish results, or switch to IDE mode for layout.",
    });
    paint();
    focusComposer();
  }, 650);
}

function sessionListOnly(): void {
  const list = document.querySelector<HTMLElement>("#session-list");
  if (list !== null) list.innerHTML = renderSessionList(store.getState());
}

function tickListOnly(): void {
  const state = store.getState();
  const list = document.querySelector<HTMLElement>("#tick-list");
  if (list !== null) list.innerHTML = renderTickList(state);
  const count = document.querySelector<HTMLElement>(".pv-tick-count");
  if (count !== null) {
    const all = filteredTicks(state);
    count.textContent = `Latest ${Math.min(all.length, state.tickLimit)} / ${all.length} ticks`;
  }
}

root.addEventListener("click", (event) => {
  const target = event.target as HTMLElement;

  const mode = target.closest<HTMLElement>(".pv-mode[data-mode]");
  if (mode !== null) {
    store.dispatch({
      type: "mode",
      mode: mode.dataset.mode === "ide" ? "ide" : "chat",
    });
    paint();
    return;
  }

  const tab = target.closest<HTMLElement>("[data-rtab]");
  if (tab !== null) {
    const value = tab.dataset.rtab;
    if (value === "browser" || value === "tasks" || value === "publish") {
      store.dispatch({ type: "right-tab", tab: value });
      paint();
    }
    return;
  }

  const sidebarView = target.closest<HTMLElement>("[data-sidebar-view]");
  if (sidebarView !== null) {
    store.dispatch({
      type: "sidebar-view",
      view:
        sidebarView.dataset.sidebarView === "timeline"
          ? "timeline"
          : "sessions",
    });
    paint();
    return;
  }

  const tick = target.closest<HTMLElement>("[data-tick-id]");
  if (tick !== null) {
    store.dispatch({ type: "tick", tickId: tick.dataset.tickId ?? null });
    paint();
    return;
  }

  if (target.closest("[data-tick-back]") !== null) {
    store.dispatch({ type: "tick", tickId: null });
    paint();
    return;
  }

  const range = target.closest<HTMLElement>("[data-tick-range]");
  if (range !== null) {
    const value = range.dataset.tickRange;
    if (value === "today" || value === "7d" || value === "all") {
      store.dispatch({ type: "tick-range", range: value });
      paint();
    }
    return;
  }

  if (target.closest("[data-tick-more]") !== null) {
    store.dispatch({ type: "tick-more" });
    paint();
    return;
  }

  if (target.closest("[data-project-toggle]") !== null) {
    store.dispatch({
      type: "project-menu",
      open: !store.getState().projectMenuOpen,
    });
    paint();
    return;
  }

  const project = target.closest<HTMLElement>("[data-project-id]");
  if (project !== null) {
    const projectId = project.dataset.projectId;
    if (projectId !== undefined) {
      store.dispatch({ type: "project", projectId });
      paint();
      focusComposer();
    }
    return;
  }

  if (target.closest("[data-new-session]") !== null) {
    store.dispatch({ type: "new-session" });
    paint();
    focusComposer();
    return;
  }

  const session = target.closest<HTMLElement>("[data-session-id]");
  if (session !== null) {
    const sessionId = session.dataset.sessionId;
    if (sessionId !== undefined) {
      store.dispatch({ type: "session", sessionId });
      paint();
      focusComposer();
    }
    return;
  }

  const task = target.closest<HTMLElement>("[data-task-id]");
  if (task !== null) {
    const taskId = task.dataset.taskId ?? null;
    const current = store.getState().taskDetailId;
    store.dispatch({
      type: "task-detail",
      taskId: current === taskId ? null : taskId,
    });
    paint();
    return;
  }

  const taskLink = target.closest<HTMLElement>("[data-task-link]");
  if (taskLink !== null) {
    const taskId = taskLink.dataset.taskLink ?? null;
    store.dispatch({ type: "right-tab", tab: "tasks" });
    store.dispatch({ type: "task-detail", taskId });
    paint();
    return;
  }

  if (target.closest("[data-task-close]") !== null) {
    store.dispatch({ type: "task-detail", taskId: null });
    paint();
    return;
  }

  if (target.closest("[data-goto-publish]") !== null) {
    store.dispatch({ type: "right-tab", tab: "publish" });
    paint();
    return;
  }

  const file = target.closest<HTMLElement>("[data-file-path]");
  if (file !== null) {
    const path = file.dataset.filePath;
    if (path !== undefined) {
      store.dispatch({ type: "open-file", path });
      paint();
    }
    return;
  }

  const detach = target.closest<HTMLElement>("[data-detach]");
  if (detach !== null) {
    const id = detach.dataset.detach;
    if (id !== undefined) {
      store.dispatch({ type: "detach", id });
      paint();
      focusComposer();
    }
    return;
  }

  const prompt = target.closest<HTMLElement>("[data-prompt]");
  if (prompt !== null) {
    const value = prompt.dataset.prompt ?? "";
    store.setDraft(value);
    const input = document.querySelector<HTMLTextAreaElement>("#composer-input");
    if (input !== null) {
      input.value = value;
      input.focus();
      input.setSelectionRange(value.length, value.length);
    }
    return;
  }

  if (target.closest("#attach") !== null) {
    document.querySelector<HTMLInputElement>("#file-input")?.click();
    return;
  }

  if (target.closest("#send") !== null) {
    sendMessage();
  }
});

root.addEventListener("input", (event) => {
  const target = event.target as HTMLInputElement | HTMLTextAreaElement;
  if (target.id === "composer-input") {
    store.setDraft(target.value);
    return;
  }
  if (target.id === "session-search") {
    store.setQuery(target.value);
    sessionListOnly();
    return;
  }
  if (target.id === "tick-search") {
    store.setTickQuery(target.value);
    tickListOnly();
  }
});

root.addEventListener("change", (event) => {
  const target = event.target as HTMLInputElement | HTMLSelectElement;
  if (target.id === "file-input") {
    const input = target as HTMLInputElement;
    const files = Array.from(input.files ?? []).map((file) => ({
      name: file.name,
      size: file.size,
    }));
    if (files.length > 0) {
      store.dispatch({ type: "attach", files: fileAttachments(files) });
      paint();
      focusComposer();
    }
    input.value = "";
    return;
  }
  if (target.id === "provider") {
    store.dispatch({
      type: "settings",
      settings: { provider: target.value as Provider },
    });
    paint();
    return;
  }
  if (target.id === "model") {
    store.dispatch({
      type: "settings",
      settings: { model: target.value },
    });
    paint();
    return;
  }
  if (target.id === "effort") {
    store.dispatch({
      type: "settings",
      settings: { effort: target.value as Effort },
    });
    paint();
    return;
  }
  if (target.id === "tick-kind") {
    const value = target.value;
    if (
      value === "all" ||
      value === "read" ||
      value === "write" ||
      value === "task" ||
      value === "verify"
    ) {
      store.dispatch({ type: "tick-kind", kind: value });
      paint();
    }
    return;
  }
  if (target.id === "tick-date") {
    store.dispatch({ type: "tick-date", date: target.value });
    paint();
  }
});

root.addEventListener("keydown", (event) => {
  const target = event.target as HTMLElement;
  if (target.id === "composer-input") {
    if (event.isComposing) return;
    if (event.key === "Enter" && !event.shiftKey) {
      event.preventDefault();
      sendMessage();
    }
    return;
  }
  if (
    event.key === "Enter" &&
    target.matches("[data-task-id]")
  ) {
    target.click();
  }
});

root.addEventListener("submit", (event) => {
  event.preventDefault();
  const form = event.target as HTMLFormElement;
  if (form.id === "browser-form") {
    const input = document.querySelector<HTMLInputElement>("#browser-url");
    if (input !== null) {
      store.dispatch({ type: "browser-url", url: input.value.trim() });
      paint();
    }
    return;
  }
  if (form.id === "publish-form") {
    const title = document.querySelector<HTMLInputElement>("#publish-title");
    const description =
      document.querySelector<HTMLTextAreaElement>("#publish-desc");
    const executor =
      document.querySelector<HTMLSelectElement>("#publish-executor");
    const priority =
      document.querySelector<HTMLSelectElement>("#publish-priority");
    const error = document.querySelector<HTMLElement>("#publish-error");
    const titleValue = title?.value.trim() ?? "";
    const descValue = description?.value.trim() ?? "";
    if (titleValue === "" || descValue === "") {
      if (error !== null) error.hidden = false;
      return;
    }
    if (error !== null) error.hidden = true;
    store.dispatch({
      type: "publish-task",
      title: titleValue,
      description: descValue,
      executor: executor?.value ?? "Unassigned",
      priority: (priority?.value ?? "normal") as Priority,
    });
    paint();
  }
});

document.addEventListener("click", (event) => {
  if (!store.getState().projectMenuOpen) return;
  const target = event.target as HTMLElement;
  if (target.closest("[data-project-toggle]") !== null) return;
  if (target.closest(".pv-project-wrap") === null) {
    store.dispatch({ type: "project-menu", open: false });
    paint();
  }
});

paint();
