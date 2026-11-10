import * as fs from "fs";
import * as path from "path";
import * as crypto from "crypto";

export type Kind =
  | "write" | "edit" | "insert" | "append"
  | "delete_path" | "restore_path" | "copy_path" | "move_path"
  | "read" | "list_dir" | "stat_path" | "stat_blob";

export interface Command {
  kind: Kind;
  path?: string;
  src?: string;
  dst?: string;
  from?: number;
  to?: number;
  after?: number;
  content?: Buffer;
}

const RESERVED = new Set(["CON", "PRN", "AUX", "NUL"]);
for (let n = 1; n <= 9; n++) {
  RESERVED.add(`COM${n}`);
  RESERVED.add(`LPT${n}`);
}

export class Workspace {
  readonly root: string;
  readonly state: string;

  constructor(root: string) {
    this.root = fs.realpathSync(fs.mkdirSync(root, { recursive: true }));
    this.state = path.join(path.dirname(this.root), `${path.basename(this.root)}.reassay`);
    fs.mkdirSync(this.state, { recursive: true });
  }

  resolve(rel: string): string {
    if (!rel || path.isAbsolute(rel)) throw new Error("invalid subtree path");
    const parts: string[] = [];
    for (const component of rel.replace(/\\/g, "/").split("/")) {
      if (component === "." || component === ".." || component === "") {
        throw new Error("invalid subtree path");
      }
      const stem = component.split(".")[0].toUpperCase();
      if (RESERVED.has(stem) || component.endsWith(".") || component.endsWith(" ")) {
        throw new Error("invalid subtree path");
      }
      parts.push(component);
    }
    const target = path.join(this.root, ...parts);
    if (target === this.root || !target.startsWith(this.root + path.sep)) {
      throw new Error("path escapes subtree");
    }
    return target;
  }

  readBytes(rel: string): Buffer {
    return fs.readFileSync(this.resolve(rel));
  }

  existsFile(rel: string): boolean {
    try {
      return fs.statSync(this.resolve(rel)).isFile();
    } catch {
      return false;
    }
  }

  writeBytes(rel: string, content: Buffer): void {
    const target = this.resolve(rel);
    fs.mkdirSync(path.dirname(target), { recursive: true });
    fs.writeFileSync(target, content);
  }

  remove(rel: string): void {
    fs.unlinkSync(this.resolve(rel));
  }

  snapshot(): Map<string, Buffer> {
    const world = new Map<string, Buffer>();
    const walk = (dir: string): void => {
      for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
        const full = path.join(dir, entry.name);
        if (entry.isDirectory()) walk(full);
        else if (entry.isFile()) world.set(path.relative(this.root, full).replace(/\\/g, "/"), fs.readFileSync(full));
      }
    };
    walk(this.root);
    return world;
  }

  private objectPath(rel: string): string {
    return path.join(this.state, "objects", rel.replace(/[/\\]/g, "__"));
  }

  private retain(rel: string, content: Buffer): void {
    const target = this.objectPath(rel);
    fs.mkdirSync(path.dirname(target), { recursive: true });
    fs.writeFileSync(target, content);
  }

  private recall(rel: string): Buffer | undefined {
    const target = this.objectPath(rel);
    return fs.existsSync(target) ? fs.readFileSync(target) : undefined;
  }

  private release(rel: string): void {
    const target = this.objectPath(rel);
    if (fs.existsSync(target)) fs.unlinkSync(target);
  }

  read(rel: string): string {
    return this.readBytes(rel).toString("utf-8");
  }

  write(rel: string, content: Buffer): void {
    this.writeBytes(rel, content);
  }

  append(rel: string, content: Buffer): void {
    this.writeBytes(rel, Buffer.concat([this.readBytes(rel), content]));
  }

  edit(rel: string, from: number, to: number, content: Buffer): void {
    const lines = this.read(rel).split("\n");
    if (from < 1 || from > to || to > lines.length) throw new Error("edit range out of bounds");
    const replacement = content.toString("utf-8").split("\n");
    const next = [...lines.slice(0, from - 1), ...replacement, ...lines.slice(to)];
    this.writeBytes(rel, Buffer.from(next.join("\n")));
  }

  insert(rel: string, after: number, content: Buffer): void {
    const lines = this.read(rel).split("\n");
    if (after > lines.length) throw new Error("insert anchor out of bounds");
    const insertion = content.toString("utf-8").split("\n");
    const next = [...lines.slice(0, after), ...insertion, ...lines.slice(after)];
    this.writeBytes(rel, Buffer.from(next.join("\n")));
  }

  deletePath(rel: string): void {
    const prior = this.readBytes(rel);
    this.retain(rel, prior);
    this.remove(rel);
  }

  restorePath(rel: string): void {
    if (this.existsFile(rel)) throw new Error("restore target already present");
    const recalled = this.recall(rel);
    if (recalled === undefined) throw new Error("no retained bytes for restore");
    this.writeBytes(rel, recalled);
    this.release(rel);
  }

  copyPath(src: string, dst: string): void {
    this.writeBytes(dst, this.readBytes(src));
  }

  movePath(src: string, dst: string): void {
    if (this.existsFile(dst)) throw new Error("move destination already present");
    this.writeBytes(dst, this.readBytes(src));
    this.remove(src);
  }

  listDir(rel: string): string[] {
    return fs.readdirSync(this.resolve(rel)).sort();
  }

  statPath(rel: string): object {
    const stat = fs.statSync(this.resolve(rel));
    return { path: rel, isFile: stat.isFile(), size: stat.size };
  }

  statBlob(rel: string): object {
    const data = this.readBytes(rel);
    return { path: rel, size: data.length, sha256: crypto.createHash("sha256").update(data).digest("hex") };
  }
}

export function inverse(ws: Workspace, command: Command): Command {
  switch (command.kind) {
    case "write":
      return ws.existsFile(command.path!)
        ? { kind: "write", path: command.path, content: ws.readBytes(command.path!) }
        : { kind: "delete_path", path: command.path };
    case "edit":
    case "insert":
    case "append":
      return { kind: "write", path: command.path, content: ws.readBytes(command.path!) };
    case "delete_path":
      ws.readBytes(command.path!);
      return { kind: "restore_path", path: command.path };
    case "restore_path":
      return { kind: "delete_path", path: command.path };
    case "copy_path":
      return ws.existsFile(command.dst!)
        ? { kind: "write", path: command.dst, content: ws.readBytes(command.dst!) }
        : { kind: "delete_path", path: command.dst };
    case "move_path":
      return { kind: "move_path", src: command.dst, dst: command.src };
    default:
      throw new Error("cannot invert observation");
  }
}

export function apply(ws: Workspace, command: Command): void {
  switch (command.kind) {
    case "write": return ws.write(command.path!, command.content!);
    case "append": return ws.append(command.path!, command.content!);
    case "edit": return ws.edit(command.path!, command.from!, command.to!, command.content!);
    case "insert": return ws.insert(command.path!, command.after!, command.content!);
    case "delete_path": return ws.deletePath(command.path!);
    case "restore_path": return ws.restorePath(command.path!);
    case "copy_path": return ws.copyPath(command.src!, command.dst!);
    case "move_path": return ws.movePath(command.src!, command.dst!);
    default: throw new Error("cannot apply observation");
  }
}
