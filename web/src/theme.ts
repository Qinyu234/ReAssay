(() => {
    type Mode = "system" | "light" | "dark";
    const storageKey = "reassay-theme";
    const labels: Record<Mode, string> = { system: "System", light: "Light", dark: "Night" };
    const host = window as Window & { __reassayThemeInitialized?: boolean };
    const media = window.matchMedia("(prefers-color-scheme: dark)");
    function isMode(value: string): value is Mode {
        return value === "system" || value === "light" || value === "dark";
    }
    function readMode(): Mode {
        try {
            const value = window.localStorage.getItem(storageKey);
            return value !== null && isMode(value) ? value : "dark";
        } catch {
            return "dark";
        }
    }
    let mode = readMode();
    function resolvedMode(): "light" | "dark" {
        return mode === "system" ? (media.matches ? "dark" : "light") : mode;
    }
    function syncControl(): void {
        const select = document.getElementById("theme-select");
        if (!(select instanceof HTMLSelectElement)) {
            return;
        }
        select.value = mode;
        select.setAttribute("aria-label", `Theme: ${labels[mode]}`);
        select.title = `Theme: ${labels[mode]}`;
    }
    function applyTheme(): void {
        const resolved = resolvedMode();
        const root = document.documentElement;
        root.dataset.theme = mode;
        root.style.colorScheme = resolved;
        const scheme = document.querySelector<HTMLMetaElement>('meta[name="color-scheme"]');
        const color = document.querySelector<HTMLMetaElement>('meta[name="theme-color"]');
        if (scheme) {
            scheme.content = resolved;
        }
        if (color) {
            color.content = getComputedStyle(root).getPropertyValue("--theme-color").trim();
        }
        syncControl();
    }
    function setMode(next: Mode): void {
        mode = next;
        try {
            window.localStorage.setItem(storageKey, mode);
        } catch {
        }
        applyTheme();
    }
    function bindControl(): void {
        const select = document.getElementById("theme-select");
        if (select instanceof HTMLSelectElement) {
            select.addEventListener("change", () => {
                if (isMode(select.value)) {
                    setMode(select.value);
                }
            });
        }
        syncControl();
    }
    function start(): void {
        applyTheme();
        if (document.readyState === "loading") {
            document.addEventListener("DOMContentLoaded", bindControl, { once: true });
        } else {
            bindControl();
        }
        media.addEventListener("change", () => {
            if (mode === "system") {
                applyTheme();
            }
        });
        window.addEventListener("storage", (event) => {
            if (event.key === storageKey || event.key === null) {
                mode = readMode();
                applyTheme();
            }
        });
    }
    if (!host.__reassayThemeInitialized) {
        host.__reassayThemeInitialized = true;
        start();
    }
})();
