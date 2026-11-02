import {
  MODELS,
  type Attachment,
  type ChatMessage,
  type PreviewAction,
  type PreviewState,
  type PreviewStore,
  type Session,
  type Task,
} from "./types.js";
import type { Seed } from "./fixtures.js";

let sequence = 0;

function nextId(prefix: string): string {
  sequence += 1;
  return `${prefix}_${Date.now().toString(36)}_${sequence}`;
}

function now(): string {
  return new Date().toLocaleTimeString("en-US", {
    hour: "2-digit",
    minute: "2-digit",
  });
}

/** 稳定实现：组件只通过 `PreviewStore` 看到状态，不依赖内部数组。 */
export function createPreviewStore(seed: Seed): PreviewStore {
  const state: PreviewState = {
    mode: "chat",
    rightTab: "browser",
    sidebarView: "sessions",
    projectId: seed.projects[0]?.id ?? "",
    sessionId: seed.sessions[0]?.id ?? "",
    sessionQuery: "",
    tickQuery: "",
    tickRange: "all",
    tickKind: "all",
    tickDate: "",
    tickLimit: 20,
    selectedTickId: null,
    draft: "",
    attachments: [],
    settings: { provider: "deepseek", model: "deepseek-v4", effort: "high" },
    projects: seed.projects,
    sessions: seed.sessions.map((item) => ({ ...item })),
    messages: [...seed.messages],
    tasks: seed.tasks.map((item) => ({ ...item })),
    ticks: seed.ticks.map((item) => ({
      ...item,
      files: [...item.files],
      reads: [...item.reads],
    })),
    files: seed.files,
    openFile: seed.openFile,
    browserUrl: "https://example.com/reassay",
    taskDetailId: null,
    projectMenuOpen: false,
  };
  const listeners = new Set<() => void>();

  function notify(): void {
    for (const listener of listeners) listener();
  }

  function session(sessionId: string): Session | undefined {
    return state.sessions.find((item) => item.id === sessionId);
  }

  function touch(sessionId: string, text: string): void {
    const item = session(sessionId);
    if (item === undefined) return;
    item.preview = text.replace(/\s+/g, " ").trim().slice(0, 80);
    item.time = now();
    item.day = "today";
    const index = state.sessions.indexOf(item);
    if (index > 0) {
      state.sessions.splice(index, 1);
      state.sessions.unshift(item);
    }
  }

  function addSession(projectId: string): Session {
    const item: Session = {
      id: nextId("s"),
      projectId,
      title: "New session",
      preview: "No messages yet",
      time: now(),
      day: "today",
    };
    state.sessions.unshift(item);
    return item;
  }

  function selectSession(sessionId: string): void {
    const item = session(sessionId);
    if (item === undefined) return;
    state.sessionId = item.id;
    state.projectId = item.projectId;
    state.sidebarView = "sessions";
    state.selectedTickId = null;
    state.draft = "";
    state.attachments = [];
    state.taskDetailId = null;
  }

  function dispatch(action: PreviewAction): void {
    switch (action.type) {
      case "mode":
        state.mode = action.mode;
        state.projectMenuOpen = false;
        break;
      case "right-tab":
        state.rightTab = action.tab;
        if (action.tab !== "tasks") state.taskDetailId = null;
        break;
      case "sidebar-view":
        state.sidebarView = action.view;
        if (action.view === "sessions") state.selectedTickId = null;
        break;
      case "project": {
        state.projectId = action.projectId;
        state.projectMenuOpen = false;
        state.selectedTickId = null;
        state.tickLimit = 20;
        const first = state.sessions.find(
          (item) => item.projectId === action.projectId,
        );
        const target = first ?? addSession(action.projectId);
        state.sessionId = target.id;
        state.draft = "";
        state.attachments = [];
        break;
      }
      case "project-menu":
        state.projectMenuOpen = action.open;
        break;
      case "session":
        selectSession(action.sessionId);
        break;
      case "new-session": {
        const item = addSession(state.projectId);
        selectSession(item.id);
        break;
      }
      case "search":
        state.sessionQuery = action.query;
        break;
      case "tick":
        state.sidebarView = "timeline";
        state.selectedTickId = action.tickId;
        break;
      case "tick-range":
        state.tickRange = action.range;
        state.tickDate = "";
        state.tickLimit = 20;
        state.selectedTickId = null;
        break;
      case "tick-kind":
        state.tickKind = action.kind;
        state.tickLimit = 20;
        state.selectedTickId = null;
        break;
      case "tick-date":
        state.tickDate = action.date;
        state.tickRange = "all";
        state.tickLimit = 20;
        state.selectedTickId = null;
        break;
      case "tick-more":
        state.tickLimit += 20;
        break;
      case "draft":
        state.draft = action.value;
        break;
      case "attach":
        state.attachments = [...state.attachments, ...action.files];
        break;
      case "detach":
        state.attachments = state.attachments.filter(
          (item) => item.id !== action.id,
        );
        break;
      case "send": {
        const text = state.draft.trim();
        if (text === "") return;
        const isFirstUser = !state.messages.some(
          (message) =>
            message.sessionId === state.sessionId && message.role === "user",
        );
        const current = session(state.sessionId);
        if (isFirstUser && current !== undefined) {
          current.title = text.replace(/\s+/g, " ").slice(0, 22);
        }
        const item: ChatMessage = {
          id: nextId("m"),
          sessionId: state.sessionId,
          role: "user",
          content: text,
          at: now(),
          attachments: state.attachments.length
            ? [...state.attachments]
            : undefined,
        };
        state.messages.push(item);
        touch(state.sessionId, text);
        state.draft = "";
        state.attachments = [];
        break;
      }
      case "assistant-reply": {
        const item: ChatMessage = {
          id: nextId("m"),
          sessionId: action.sessionId,
          role: "assistant",
          content: action.text,
          at: now(),
        };
        state.messages.push(item);
        touch(action.sessionId, action.text);
        break;
      }
      case "settings": {
        const previous = state.settings;
        const merged = { ...previous, ...action.settings };
        if (
          action.settings.provider !== undefined &&
          !MODELS[merged.provider].includes(merged.model)
        ) {
          merged.model = MODELS[merged.provider][0];
        }
        state.settings = merged;
        break;
      }
      case "browser-url":
        state.browserUrl = action.url;
        break;
      case "publish-task": {
        const title = action.title.trim();
        const description = action.description.trim();
        if (title === "" || description === "") return;
        const task: Task = {
          id: nextId("t"),
          projectId: state.projectId,
          sessionId: state.sessionId,
          title,
          description,
          status: "queued",
          priority: action.priority,
          executor: action.executor,
          progress: 0,
          updatedAt: "Just now",
        };
        state.tasks.unshift(task);
        state.messages.push({
          id: nextId("m"),
          sessionId: state.sessionId,
          role: "system",
          content: `Task published: ${title}`,
          at: now(),
          taskId: task.id,
        });
        touch(state.sessionId, `Task published: ${title}`);
        state.rightTab = "tasks";
        state.taskDetailId = task.id;
        break;
      }
      case "task-detail":
        state.taskDetailId = action.taskId;
        break;
      case "open-file":
        state.openFile = action.path;
        break;
    }
    notify();
  }

  return {
    getState: () => state,
    dispatch,
    setDraft: (value) => {
      state.draft = value;
    },
    setQuery: (value) => {
      state.sessionQuery = value;
    },
    setTickQuery: (value) => {
      state.tickQuery = value;
    },
    subscribe: (listener) => {
      listeners.add(listener);
      return () => {
        listeners.delete(listener);
      };
    },
  };
}

export function fileAttachments(
  files: ReadonlyArray<{ name: string; size: number }>,
): Attachment[] {
  return files.map((file) => ({
    id: nextId("a"),
    name: file.name,
    size: file.size,
  }));
}
