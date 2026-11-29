import { isRecord } from "./decode.js";

function scalar(value: unknown): string {
  if (typeof value === "string") {
    return value;
  }
  if (typeof value === "number" && Number.isFinite(value)) {
    return String(value);
  }
  if (typeof value === "boolean") {
    return value ? "true" : "false";
  }
  return "—";
}

export function text(value: unknown): string {
  return value === undefined || value === null ? "" : scalar(value);
}

export function excerpt(value: unknown, limit = 120): string {
  const source = text(value).replace(/\s+/g, " ").trim();
  return source.length > limit ? `${source.slice(0, Math.max(0, limit - 1))}…` : source;
}

export function id(value: unknown, limit = 12): string {
  const source = text(value);
  if (source === "") {
    return "";
  }
  return source.length > limit ? `${source.slice(0, Math.max(0, limit - 1))}…` : source;
}

export function status(value: unknown): string {
  const source = text(value).replace(/[\u0000-\u001f\u007f]/g, "").trim();
  return source === "" ? "unknown" : excerpt(source, 64);
}

function milliseconds(value: unknown): number | null {
  if (typeof value === "number") {
    return Number.isFinite(value) && value >= 0 && value <= 8640000000000000 ? value : null;
  }
  if (typeof value === "string" && value.trim() !== "") {
    const parsed = Date.parse(value);
    return Number.isFinite(parsed) ? parsed : null;
  }
  if (isRecord(value) && typeof value.wall_ms === "number") {
    const wall = value.wall_ms;
    return Number.isSafeInteger(wall) && wall >= 0 && wall <= 8640000000000000 ? wall : null;
  }
  return null;
}

export function date(value: unknown): string {
  const ms = milliseconds(value);
  if (ms === null) {
    return "—";
  }
  try {
    return new Date(ms).toLocaleString();
  } catch {
    return "—";
  }
}

export function hlc(value: unknown): string {
  const ms = milliseconds(value);
  if (ms === null) {
    return typeof value === "string" ? excerpt(value, 80) : "—";
  }
  const counter = isRecord(value) && typeof value.counter === "number" && Number.isSafeInteger(value.counter) && value.counter >= 0 ? value.counter : null;
  const node = isRecord(value) && typeof value.node === "string" ? excerpt(value.node, 32) : "";
  if (counter === null) {
    return "—";
  }
  try {
    const moment = new Date(ms);
    const time = moment.toLocaleTimeString([], { hour12: false, hour: "2-digit", minute: "2-digit", second: "2-digit" });
    return `${time}.${String(moment.getMilliseconds()).padStart(3, "0")} #${counter}${node ? ` ${node}` : ""}`;
  } catch {
    return `#${counter}${node ? ` ${node}` : ""}`;
  }
}

export function counter(value: unknown): string {
  return typeof value === "number" && Number.isSafeInteger(value) && value >= 0 ? String(value) : "—";
}
