// ReAssay TypeScript / Node.js zero-dependency shim (local Windows & Linux).
import * as net from "node:net";

let nextReqId = 1;

export class ReassayShimError extends Error {
  constructor(message: string) {
    super(message);
    this.name = "ReassayShimError";
  }
}

function requireEnv(key: string): string {
  const val = process.env[key]?.trim();
  if (!val) {
    throw new ReassayShimError(`Missing required environment variable: ${key}`);
  }
  return val;
}

function snapId(override?: string): string {
  return override ?? requireEnv("REASSAY_BASE_SNAP_ID");
}

interface RpcResponse {
  error?: { code: number; message: string };
  result?: {
    content?: Array<{ type: string; text?: string }>;
    isError?: boolean;
  };
}

async function callTool(name: string, args: Record<string, unknown>): Promise<string> {
  const addr = requireEnv("REASSAY_BRIDGE_ADDR");
  const token = requireEnv("REASSAY_BRIDGE_TOKEN");
  const sep = addr.lastIndexOf(":");
  const host = addr.slice(0, sep);
  const port = Number(addr.slice(sep + 1));

  const payload = JSON.stringify({
    jsonrpc: "2.0",
    id: nextReqId++,
    method: "tools/call",
    params: { name, token, arguments: args },
  }) + "\n";

  const line = await new Promise<string>((resolve, reject) => {
    const socket = net.createConnection({ host, port }, () => {
      socket.write(payload, "utf8");
    });
    let buf = "";
    socket.setEncoding("utf8");
    socket.on("data", (chunk: string) => {
      buf += chunk;
      const nl = buf.indexOf("\n");
      if (nl !== -1) {
        socket.end();
        resolve(buf.slice(0, nl));
      }
    });
    socket.on("error", (err: Error) => reject(new ReassayShimError(err.message)));
  });

  const resp = JSON.parse(line) as RpcResponse;
  if (resp.error) {
    throw new ReassayShimError(resp.error.message);
  }
  const text = resp.result?.content?.[0]?.text ?? "";
  if (resp.result?.isError) {
    throw new ReassayShimError(text || `Execution failed in '${name}'`);
  }
  return text;
}

export function cat(path: string, opts?: { startLine?: number; endLine?: number; baseSnapId?: string }): Promise<string> {
  const args: Record<string, unknown> = { path, base_snap_id: snapId(opts?.baseSnapId) };
  if (opts?.startLine !== undefined) args.start_line = opts.startLine;
  if (opts?.endLine !== undefined) args.end_line = opts.endLine;
  return callTool("cat", args);
}

export function ls(dirPath = ".", baseSnapId?: string): Promise<string> {
  return callTool("ls", { dir_path: dirPath, base_snap_id: snapId(baseSnapId) });
}

export function grep(dirPath: string, pattern: string, limit = 200, baseSnapId?: string): Promise<string> {
  return callTool("grep", { dir_path: dirPath, pattern, limit, base_snap_id: snapId(baseSnapId) });
}

export function diff(snapA: string, snapB: string, path?: string): Promise<string> {
  const args: Record<string, unknown> = { snap_a: snapA, snap_b: snapB };
  if (path !== undefined) args.path = path;
  return callTool("diff", args);
}

export function sed(path: string, startLine: number, endLine: number, newText: string, baseSnapId?: string): Promise<string> {
  return callTool("sed", {
    path,
    start_line: startLine,
    end_line: endLine,
    new_text: newText,
    base_snap_id: snapId(baseSnapId),
  });
}

export function rm(path: string, baseSnapId?: string): Promise<string> {
  return callTool("rm", { path, base_snap_id: snapId(baseSnapId) });
}

export function rmRestore(path: string, preSha256: string, baseSnapId?: string): Promise<string> {
  return callTool("rm_restore", { path, pre_sha256: preSha256, base_snap_id: snapId(baseSnapId) });
}

export function mv(src: string, dst: string, baseSnapId?: string): Promise<string> {
  return callTool("mv", { src, dst, base_snap_id: snapId(baseSnapId) });
}

export function mkdir(dirPath: string, baseSnapId?: string): Promise<string> {
  return callTool("mkdir", { dir_path: dirPath, base_snap_id: snapId(baseSnapId) });
}

export function rmdir(dirPath: string, baseSnapId?: string): Promise<string> {
  return callTool("rmdir", { dir_path: dirPath, base_snap_id: snapId(baseSnapId) });
}

export function curl(url: string, headOnly = false): Promise<string> {
  return callTool("curl", { url, method: headOnly ? "HEAD" : "GET" });
}

export function bash(script: string, baseSnapId?: string): Promise<string> {
  return callTool("bash", { script, base_snap_id: snapId(baseSnapId) });
}

export function execBlocked(): never {
  throw new ReassayShimError(
    "Raw OS process spawn is forbidden in Run Plane. " +
    "Rewrite using reassay_shim.{bash, cat, ls, grep, sed, mv, rm, mkdir, rmdir, curl}."
  );
}
