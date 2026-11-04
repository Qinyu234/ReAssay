"""仓库选择：**一个服务看着多个状态目录。**

## 为什么需要它

人类 2026-11-04：

> **"选择时间段，和仓库，应该是这样。毕竟我 fork 回测的会有点多。"**

回测一多，"这次跑在哪条历史上"就不能靠"当前进程绑定的那个目录"来回答。
所以服务不再是"一个状态目录"，而是**一条仓库列表 + 一个当前选中项**：

```text
GET  /v1/repos            有哪些仓库（名字、路径、是否可打开）
POST /v1/repos/select     {repo} 换一个当前选中的
```

切换之后，`/v1/view`、`/v1/snapshots`、`/v1/commands` 等**全部作用于新仓库**——
不在几十个路由里各加一个 `?repo=`，因为那样每个入口都要重新判一遍
"这个 repo 能不能写"，而判据只能有一处。

## 三条纪律

1. **切换是只读的安全操作**：它不写任何仓库，只是换一个指针。
2. **打开失败就退回原仓库**：新仓库打不开（文件坏了、路径不在允许的根下）
   时，当前选择**不变**——半个切换比没有切换更坏。
3. **写入锁跟着仓库走**：切换与写都拿同一把锁，所以 `select` 不会在
   一次提交的中途把 `self._gateway` 换掉。
"""

from __future__ import annotations

import json
import os
from dataclasses import dataclass
from pathlib import Path

__all__ = [
    "RepoEntry",
    "RepoError",
    "RepoRegistry",
    "discover_repos",
    "REPOS_FILE",
]


REPOS_FILE = "repos.json"
"""仓库列表。放在服务启动时用的那个目录里（`<state>/repos.json`）。"""


class RepoError(Exception):
    """仓库操作失败。**与"世界坏了"分开**：这是选择层的问题。"""


@dataclass(frozen=True, slots=True)
class RepoEntry:
    """一条仓库。**名字是人给的，路径是绝对的。**"""

    name: str
    path: str
    paths: tuple[str, ...]
    """工作区范围（打开时用）。空 = 由发现逻辑推断。"""
    current: bool = False

    def to_json(self) -> dict[str, object]:
        return {
            "name": self.name,
            "path": self.path,
            "paths": list(self.paths),
            "current": self.current,
            "exists": Path(self.path).is_dir(),
        }


def discover_repos(*roots: Path) -> tuple[tuple[str, Path], ...]:
    """在一组根目录下找**看起来像状态目录**的东西。

    判据只有一条：目录里有 `snapshots.jsonl`。那是每个状态目录必有的文件
    （`StatePaths.snapshots`），而"有 `objects/` 但没有快照链"的目录是半成品，
    不当仓库列出来。

    **不递归进 `forks/`**：fork 是仓库里的回测分支，由仓库自己回答
    "我有哪些 fork"，不该在顶层和仓库平起平坐。
    """
    found: list[tuple[str, Path]] = []
    seen: set[Path] = set()
    for root in roots:
        base = Path(root).expanduser()
        if not base.is_dir():
            continue
        for child in sorted(base.iterdir()):
            if not child.is_dir() or child.name in ("forks", "repo", "index"):
                continue
            resolved = child.resolve()
            if resolved in seen:
                continue
            if (resolved / "snapshots.jsonl").exists():
                seen.add(resolved)
                found.append((child.name, resolved))
    return tuple(found)


class RepoRegistry:
    """仓库列表 + 当前选中项。**切换失败不改变现状。**"""

    def __init__(
        self,
        *,
        current: Path,
        current_paths: tuple[str, ...],
        registry_path: Path | None = None,
    ) -> None:
        self._current = current.resolve()
        self._current_paths = tuple(current_paths)
        # **启动时那个仓库永远留在名单里**：它是这个服务的根，切走之后
        # 还得能切回来。只靠 `entries()` 的"补当前"会把它丢掉——
        # 切到 beta 之后，"当前"成了 beta，于是 alpha 不在列表里、
        # 按名字找它也找不到（`unknown_repo`）。那是一次不可逆的误锁。
        self._home = self._current
        self._home_paths = self._current_paths
        self._path = (
            registry_path
            if registry_path is not None
            else self._current / REPOS_FILE
        )
        self._entries: dict[str, tuple[Path, tuple[str, ...]]] = {
            self._home.name: (self._home, self._home_paths)
        }

    @property
    def home(self) -> Path:
        """启动时那个仓库。**它不能从名单里消失。**"""
        return self._home

    # ------------------------------------------------------------- 读

    @property
    def current(self) -> Path:
        return self._current

    @property
    def current_paths(self) -> tuple[str, ...]:
        return self._current_paths

    @property
    def registry_path(self) -> Path:
        return self._path

    def entries(self) -> tuple[RepoEntry, ...]:
        """列出全部仓库。**启动时的那个永远在**，哪怕现在选的是别的。"""
        return tuple(
            RepoEntry(
                name=name,
                path=str(path),
                paths=paths,
                current=path == self._current,
            )
            for name, (path, paths) in sorted(self._entries.items())
        )

    def resolve(self, name: str) -> tuple[Path, tuple[str, ...]]:
        """名字 → `(路径, 范围)`。**找不到就是 `RepoError`，不猜。**"""
        key = name.strip()
        if not key:
            raise RepoError("仓库名不能为空。")
        found = self._entries.get(key)
        if found is None:
            raise RepoError(
                f"没有仓库 {key!r}；已知的："
                f"{', '.join(entry.name for entry in self.entries())}。"
            )
        return found

    # ------------------------------------------------------------- 写

    def add(
        self, name: str, path: str | Path, *, paths: tuple[str, ...] = ()
    ) -> RepoEntry:
        """登记一个仓库。**只登记，不切换。**"""
        clean = name.strip()
        if not clean:
            raise RepoError("仓库名不能为空。")
        resolved = Path(path).expanduser().resolve()
        if not resolved.is_dir():
            raise RepoError(f"仓库目录 {resolved} 不存在。")
        if not (resolved / "snapshots.jsonl").exists():
            raise RepoError(
                f"{resolved} 里没有 snapshots.jsonl；它不像一个状态目录。"
            )
        scope = tuple(paths) or self._current_paths
        self._entries[clean] = (resolved, scope)
        self._save()
        return RepoEntry(
            name=clean,
            path=str(resolved),
            paths=scope,
            current=resolved == self._current,
        )

    def select(self, name: str) -> RepoEntry:
        """切到另一个仓库。**打开失败不改变现状**（调用方在建好 gateway 之后调它）。"""
        path, paths = self.resolve(name)
        self._current = path
        self._current_paths = paths
        return next(
            entry for entry in self.entries() if entry.path == str(path)
        )

    def load(self) -> int:
        """从 `repos.json` 装入其它仓库。返回装入条数。

        文件格式故意朴素：`{"repos": [{"name":…, "path":…, "paths":[…]}]}`。
        读不懂的行跳过——**一个坏条目不该让整张表失效**。
        """
        if not self._path.exists():
            return 0
        try:
            raw = json.loads(self._path.read_text(encoding="utf-8"))
        except json.JSONDecodeError:
            return 0
        if not isinstance(raw, dict):
            return 0
        rows = raw.get("repos")
        if not isinstance(rows, list):
            return 0
        loaded = 0
        for row in rows:
            if not isinstance(row, dict):
                continue
            name = row.get("name")
            path = row.get("path")
            if not isinstance(name, str) or not isinstance(path, str):
                continue
            resolved = Path(path).expanduser().resolve()
            if not resolved.is_dir():
                continue
            paths = row.get("paths")
            scope = (
                tuple(str(item) for item in paths)
                if isinstance(paths, list) and paths
                else self._current_paths
            )
            self._entries[name] = (resolved, scope)
            loaded += 1
        return loaded

    def _save(self) -> None:
        """原子写。**列表是可丢的便利数据**，不是历史。

        **不写当前仓库**：它是启动参数，不是登记项。写进去的话，下一次
        `load()` 会把它登记一遍，而 `entries()` 本来就会补上它——
        于是同一个仓库在列表里出现两次。
        """
        payload = {
            "repos": [
                {"name": entry.name, "path": entry.path, "paths": list(entry.paths)}
                for entry in self.entries()
                # **启动时那个是启动参数，不是登记项**：写进文件的话，
                # 下一次换一个 `--state` 启动就会多出一条别人的旧仓库。
                if Path(entry.path) != self._home
            ]
        }
        self._path.parent.mkdir(parents=True, exist_ok=True)
        tmp = self._path.with_suffix(".tmp")
        tmp.write_text(
            json.dumps(payload, ensure_ascii=False, indent=2) + "\n",
            encoding="utf-8",
        )
        os.replace(tmp, self._path)
