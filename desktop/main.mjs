/**
 * Electron desktop shell: process lifecycle only.
 * Spawns `uv run python -m reassay.kernel`, waits for server.json, loads the URL.
 * No product semantics — window content is the same local HTTP as the browser.
 */

import { app, BrowserWindow } from "electron";
import { spawn } from "node:child_process";
import {
  createWriteStream,
  existsSync,
  mkdirSync,
  readFileSync,
  rmSync,
} from "node:fs";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const __dirname = dirname(fileURLToPath(import.meta.url));
const LOADER = join(__dirname, "loader", "index.html");

/** @type {import('node:child_process').ChildProcess | null} */
let serverChild = null;
/** @type {string | null} */
let discoveryPath = null;
/** @type {BrowserWindow | null} */
let mainWindow = null;

const gotLock = app.requestSingleInstanceLock();
if (!gotLock) {
  app.quit();
} else {
  app.on("second-instance", () => {
    if (mainWindow) {
      if (mainWindow.isMinimized()) mainWindow.restore();
      mainWindow.focus();
    }
  });
  app.whenReady().then(() => void start());
  app.on("window-all-closed", () => {
    stopServer();
    app.quit();
  });
  app.on("before-quit", () => stopServer());
}

async function start() {
  mainWindow = new BrowserWindow({
    width: 1440,
    height: 900,
    minWidth: 960,
    minHeight: 620,
    show: true,
    title: "Reassay",
    webPreferences: {
      contextIsolation: true,
      nodeIntegration: false,
      sandbox: true,
    },
  });
  await mainWindow.loadFile(LOADER);

  try {
    const root = findRoot();
    const stateDir = process.env.REASSAY_STATE
      ? resolve(process.env.REASSAY_STATE)
      : join(root, ".reassay");
    mkdirSync(stateDir, { recursive: true });
    discoveryPath = join(stateDir, "server.json");
    try {
      rmSync(discoveryPath, { force: true });
    } catch {
      /* ignore stale lock */
    }

    const paths = (process.env.REASSAY_PATHS || "docs")
      .split(";")
      .map((p) => p.trim())
      .filter(Boolean);
    const logPath = join(stateDir, "desktop-server.log");
    const log = createWriteStream(logPath, { flags: "w" });

    const args = [
      "run",
      "python",
      "-m",
      "reassay.kernel",
      "--state",
      stateDir,
      "--bootstrap-grants",
    ];
    for (const path of paths) {
      args.push("--paths", path);
    }

    serverChild = spawn("uv", args, {
      cwd: root,
      env: { ...process.env, REASSAY_ROOT: root },
      stdio: ["ignore", "pipe", "pipe"],
      windowsHide: true,
    });
    serverChild.stdout?.pipe(log);
    serverChild.stderr?.pipe(log);

    const url = await waitForServer(discoveryPath, serverChild, logPath);
    if (!mainWindow.isDestroyed()) {
      await mainWindow.loadURL(url);
    }
  } catch (error) {
    const message = error instanceof Error ? error.message : String(error);
    await showError(message);
  }
}

/**
 * @param {string} discovery
 * @param {import('node:child_process').ChildProcess} child
 * @param {string} logPath
 */
function waitForServer(discovery, child, logPath) {
  const deadline = Date.now() + 40_000;
  return new Promise((resolvePromise, reject) => {
    const timer = setInterval(() => {
      if (child.exitCode !== null) {
        clearInterval(timer);
        reject(
          new Error(
            `Local server exited early (exit code: ${child.exitCode}). Log: ${logPath}`,
          ),
        );
        return;
      }
      try {
        const text = readFileSync(discovery, "utf8");
        const value = JSON.parse(text);
        const url = value?.url;
        if (typeof url === "string" && url.startsWith("http://127.0.0.1:")) {
          clearInterval(timer);
          resolvePromise(url);
          return;
        }
      } catch {
        /* not ready */
      }
      if (Date.now() > deadline) {
        clearInterval(timer);
        reject(new Error(`Timed out waiting for server.json. Log: ${logPath}`));
      }
    }, 150);
  });
}

/** @param {string} message */
async function showError(message) {
  if (!mainWindow || mainWindow.isDestroyed()) {
    console.error(message);
    return;
  }
  const quoted = JSON.stringify(message);
  await mainWindow.webContents.executeJavaScript(
    `window.reassayError(${quoted});`,
  );
  console.error(message);
}

function stopServer() {
  const child = serverChild;
  const discovery = discoveryPath;
  serverChild = null;
  discoveryPath = null;
  if (!child) {
    if (discovery) {
      try {
        rmSync(discovery, { force: true });
      } catch {
        /* ignore */
      }
    }
    return;
  }
  if (process.platform === "win32" && child.pid) {
    spawn("taskkill", ["/PID", String(child.pid), "/T", "/F"], {
      stdio: "ignore",
      windowsHide: true,
    });
  } else {
    child.kill();
  }
  if (discovery) {
    try {
      rmSync(discovery, { force: true });
    } catch {
      /* ignore */
    }
  }
}

function findRoot() {
  if (process.env.REASSAY_ROOT) {
    const path = resolve(process.env.REASSAY_ROOT);
    if (existsSync(join(path, "pyproject.toml"))) return path;
    throw new Error(`REASSAY_ROOT=${path} has no pyproject.toml`);
  }
  for (const start of [process.cwd(), __dirname]) {
    const found = walkUp(start);
    if (found) return found;
  }
  throw new Error(
    "Cannot find Reassay repo root; set REASSAY_ROOT to the directory with pyproject.toml.",
  );
}

/** @param {string} start */
function walkUp(start) {
  let current = resolve(start);
  for (;;) {
    if (existsSync(join(current, "pyproject.toml"))) return current;
    const parent = dirname(current);
    if (parent === current) return null;
    current = parent;
  }
}
