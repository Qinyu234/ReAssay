/**
 * **选择器：仓库 + 时间段。** 所有脸共用的一条。
 *
 * 人类 2026-11-04：
 *
 * > **"选择时间段，和仓库，应该是这样。毕竟我 fork 回测的会有点多。"**
 *
 * 所以它不是一个页，是一条**常驻的选择带**：左边是"我在哪个仓库"，
 * 右边是"我看哪段时间"。回测一多，这两个问题就必须能随时回答，
 * 而不是每次去改命令行参数。
 *
 * ## 两条纪律
 *
 * 1. **选择器不改历史**。换仓库只是换一个指针；选时间段只是换一个过滤。
 *    它不写、不 fork、不 checkpoint。
 * 2. **切换失败要看得见**。后端在打开失败时不换指针，所以这里必须
 *    把"还是原来那个"说出来——否则人会以为切换成功了。
 */

import type { Api } from "./api.js";
import { esc } from "./chrome.js";
import type { RepoEntry, SnapshotMoment } from "./types.js";

/** 时间段的三种用法：最近一段 / 自定义两端 / 全时段。 */
export interface TimeRange {
  since: number | null;
  until: number | null;
  label: string;
}

export const ALL_TIME: TimeRange = { since: null, until: null, label: "All time" };

/** 把一条快照的 `at` 写成 `11-04 20:31`。**本地时区，不猜 UTC。** */
export function stamp(at: number | null): string {
  if (at === null) return "—";
  const d = new Date(at * 1000);
  const pad = (n: number) => String(n).padStart(2, "0");
  return `${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

/** ISO 本地时间串 → Unix 秒。空串是 `null`（表示"不限"）。 */
export function parseEdge(raw: string): number | null {
  const text = raw.trim();
  if (text === "") return null;
  const value = new Date(text).getTime();
  return Number.isNaN(value) ? null : Math.floor(value / 1000);
}

/** Unix 秒 → `<input type="datetime-local">` 要的值（本地时区）。 */
export function toLocalInput(seconds: number | null): string {
  if (seconds === null) return "";
  const d = new Date(seconds * 1000);
  const pad = (n: number) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

/** 一条选择带。**空仓库列表也要渲染**——那时说明的是"只有一个"。 */
export function pickerMarkup(
  repos: RepoEntry[],
  range: TimeRange,
  moments: SnapshotMoment[],
): string {
  const options = repos
    .map(
      (repo) =>
        `<option value="${esc(repo.name)}"${repo.current ? " selected" : ""}${repo.exists ? "" : " disabled"}>${esc(repo.name)}${repo.exists ? "" : " (missing)"}</option>`,
    )
    .join("");
  const count =
    moments.length === 0
      ? "no snapshots in range"
      : `${moments.length} snapshot${moments.length === 1 ? "" : "s"}`;
  const first = moments[0];
  const last = moments[moments.length - 1];
  const span =
    first && last ? `${stamp(first.at)} → ${stamp(last.at)}` : "—";
  return `<div class="picker" id="picker">
    <label class="pick">
      <span>Repo</span>
      <select id="picker-repo" aria-label="Repository">${options}</select>
    </label>
    <label class="pick">
      <span>From</span>
      <input id="picker-since" type="datetime-local" value="${toLocalInput(range.since)}" aria-label="From">
    </label>
    <label class="pick">
      <span>To</span>
      <input id="picker-until" type="datetime-local" value="${toLocalInput(range.until)}" aria-label="To">
    </label>
    <button id="picker-apply" type="button">Apply</button>
    <button id="picker-all" type="button">All time</button>
    <span class="pick-meta" id="picker-meta">${esc(range.label)} · ${esc(count)} · ${esc(span)}</span>
    <span class="pick-status" id="picker-status" role="status"></span>
  </div>`;
}

/** 把选择带装到 `host` 里，并把事件接上。**返回当前的取数函数。** */
export interface PickerHandle {
  range(): TimeRange;
  refresh(): Promise<void>;
  onChange(listener: (range: TimeRange) => void): void;
  /** 换仓库之后调一次。**换仓库与换时间段不是一回事**：前者整条链都变了，
   *  页面必须全量重取；后者只是少看几条。 */
  onRepoSwitched(listener: () => void): void;
}

export function mountPicker(
  host: HTMLElement,
  api: Api,
  initial: TimeRange = ALL_TIME,
): PickerHandle {
  let repos: RepoEntry[] = [];
  let range: TimeRange = initial;
  let moments: SnapshotMoment[] = [];
  const listeners: Array<(range: TimeRange) => void> = [];
  const repoListeners: Array<() => void> = [];

  const status = (text: string): void => {
    const node = host.querySelector<HTMLElement>("#picker-status");
    if (node) node.textContent = text;
  };

  const paint = (): void => {
    host.innerHTML = pickerMarkup(repos, range, moments);
    wire();
  };

  const wire = (): void => {
    host.querySelector<HTMLSelectElement>("#picker-repo")?.addEventListener(
      "change",
      async (event) => {
        const name = (event.target as HTMLSelectElement).value;
        status(`switching to ${name}…`);
        try {
          const result = await api.selectRepo(name);
          // **后端在打开失败时不换指针**，所以"没换"必须说出来。
          status(result.changed ? `now in ${name}` : "already here");
          await load();
          if (result.changed) {
            for (const listener of repoListeners) listener();
          }
        } catch (error) {
          status(`switch failed: ${String(error)}`);
          await load();
        }
      },
    );
    host.querySelector<HTMLButtonElement>("#picker-apply")?.addEventListener(
      "click",
      () => {
        const since = parseEdge(
          host.querySelector<HTMLInputElement>("#picker-since")?.value ?? "",
        );
        const until = parseEdge(
          host.querySelector<HTMLInputElement>("#picker-until")?.value ?? "",
        );
        range = {
          since,
          until,
          label:
            since === null && until === null
              ? "All time"
              : `${since === null ? "…" : stamp(since)} → ${until === null ? "…" : stamp(until)}`,
        };
        for (const listener of listeners) listener(range);
        void load();
      },
    );
    host.querySelector<HTMLButtonElement>("#picker-all")?.addEventListener(
      "click",
      () => {
        range = ALL_TIME;
        for (const listener of listeners) listener(range);
        void load();
      },
    );
  };

  const load = async (): Promise<void> => {
    try {
      const [list, window] = await Promise.all([
        api.repos(),
        api.moments(range.since ?? undefined, range.until ?? undefined),
      ]);
      repos = list.repos;
      moments = window.snapshots;
      status("");
    } catch (error) {
      repos = [];
      moments = [];
      status(`cannot list repos: ${String(error)}`);
    }
    paint();
  };

  return {
    range: () => range,
    refresh: load,
    onChange(listener) {
      listeners.push(listener);
    },
    onRepoSwitched(listener) {
      repoListeners.push(listener);
    },
  };
}
