export { requestSessionSelection } from "./event_data.js";

const PORTRAIT = "(max-width: 900px) and (orientation: portrait)";
let wired = false;
let open = false;
let invoker: HTMLButtonElement | null = null;

function portrait(): boolean {
  return window.matchMedia(PORTRAIT).matches;
}

function workPanel(): HTMLElement | null {
  return document.getElementById("brief-work-panel");
}

function workToggle(): HTMLButtonElement | null {
  const node = document.getElementById("brief-work-toggle");
  return node instanceof HTMLButtonElement ? node : null;
}

export function syncWorkDrawer(returnFocus = false): void {
  const panel = workPanel();
  const toggle = workToggle();
  const shell = document.querySelector<HTMLElement>(".app-shell");
  const page = document.querySelector<HTMLElement>('[data-page="brief"]');
  const drawer = portrait();
  if (!drawer || page?.hidden) {
    open = false;
  }
  panel?.classList.toggle("is-open", open);
  toggle?.setAttribute("aria-expanded", String(open || !drawer));
  panel?.toggleAttribute("aria-hidden", drawer && !open);
  panel?.toggleAttribute("inert", drawer && !open);
  if (open && drawer) {
    panel?.setAttribute("role", "dialog");
    panel?.setAttribute("aria-modal", "true");
  } else {
    panel?.removeAttribute("role");
    panel?.removeAttribute("aria-modal");
  }
  shell?.classList.toggle("has-drawer-open", !!shell.querySelector(".drawer-panel.is-open"));
  if (returnFocus && !open) {
    const target = invoker?.isConnected && invoker.getClientRects().length ? invoker : document.querySelector<HTMLElement>(".page:not([hidden]) h1");
    target?.focus();
  }
}

function closeWorkDrawer(): void {
  if (!open) {
    return;
  }
  open = false;
  syncWorkDrawer(true);
}

function drawerFocusables(): HTMLElement[] {
  const panel = workPanel();
  if (!panel) {
    return [];
  }
  return Array.from(panel.querySelectorAll<HTMLElement>('button:not([disabled]), select:not([disabled]), input:not([disabled]), textarea:not([disabled]), a[href], [tabindex]:not([tabindex="-1"])'))
    .filter((node) => node.getClientRects().length > 0);
}

function drawerKeydown(event: KeyboardEvent): void {
  if (!open || !portrait() || event.defaultPrevented || document.querySelector("dialog[open]")) {
    return;
  }
  if (event.key === "Escape") {
    event.preventDefault();
    closeWorkDrawer();
    return;
  }
  if (event.key !== "Tab") {
    return;
  }
  const items = drawerFocusables();
  const first = items[0];
  const last = items[items.length - 1];
  if (!first || !last) {
    return;
  }
  if (event.shiftKey && document.activeElement === first) {
    event.preventDefault();
    last.focus();
  } else if (!event.shiftKey && document.activeElement === last) {
    event.preventDefault();
    first.focus();
  }
}

export function wireWorkDrawer(): void {
  if (wired) {
    return;
  }
  wired = true;
  workToggle()?.addEventListener("click", (event) => {
    if (!portrait()) {
      return;
    }
    invoker = workToggle();
    open = !open;
    syncWorkDrawer();
    if (open) {
      workPanel()?.querySelector<HTMLElement>("[data-drawer-close]")?.focus();
    } else {
      syncWorkDrawer(true);
    }
    event.preventDefault();
  });
  document.querySelector<HTMLElement>('[data-drawer-close="brief-work"]')?.addEventListener("click", closeWorkDrawer);
  document.querySelector<HTMLElement>("[data-drawer-scrim]")?.addEventListener("click", closeWorkDrawer);
  document.addEventListener("keydown", drawerKeydown);
  document.addEventListener("click", (event) => {
    const target = event.target instanceof Element ? event.target.closest<HTMLButtonElement>("[data-page-target]") : null;
    if (open && target && target.dataset.pageTarget !== "brief") {
      closeWorkDrawer();
    }
  });
  window.matchMedia(PORTRAIT).addEventListener("change", () => syncWorkDrawer(true));
  window.addEventListener("hashchange", () => syncWorkDrawer(true));
  syncWorkDrawer();
}
