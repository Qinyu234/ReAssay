"""判据：**拆开的层不许悄悄粘回去。**

2026-10-30 的精简把 `interface` 拆成 `interface` + `rows`、把 `server` 拆成
`api` + `server` + `serve`、把 `main.ts` 拆成 `main` + `panel` + `command`。
这些边界不是审美，每一条都对应一个"读代码时会被误导"的具体问题：

- `command` 一旦认识 `Instruction`，`command ⇄ interface` 就是第二个环；
- `rows` 一旦认识 `Gateway`，任何渲染端都会连带拉进整个后端；
- `api` 一旦拿到 socket，「路由能脱离传输单独测」就没了；
- `serve` 一旦被 `server` import，入口就又有两份。

这是**静态约束**：只读 import，不启动任何东西。

**一个例外**：`test_served_entry_point_still_works` 要起子进程跑三个入口的
`--help`——"入口还在"这件事静态读不出来。它启动的子进程显式带 `PYTHONPATH`，
理由见 `_child_env`。
"""

from __future__ import annotations

import ast
import pathlib
import os

import pytest

ROOT = pathlib.Path(__file__).resolve().parent.parent
KERNEL = ROOT / "src" / "reassay" / "kernel"
WEB = ROOT / "web" / "src"


def _child_env() -> dict[str, str]:
    """子进程环境：把 `<repo>/src` 挂到 `PYTHONPATH`。

    ## 为什么不能光靠 `sys.executable`

    子进程能不能 `import reassay` 取决于**装没装过**，而不是当前目录：
    开发 venv 里是可编辑安装，变异沙箱 `mutants/` 里不是。少了这一步，
    `python -m reassay.kernel --help` 返回 1，而 mutmut 在**收集统计**阶段
    遇到任何失败就整轮作废（2026-11-05 实测，0/18566 判决）。

    显式给出路径之后两种环境都对；在沙箱里 `ROOT` 就是沙箱自己，
    挂上去的是**变异后的**源码——那正是变异测试要的。
    """
    env = dict(os.environ)
    src = str(ROOT / "src")
    existing = env.get("PYTHONPATH", "")
    env["PYTHONPATH"] = src if not existing else f"{src}{os.pathsep}{existing}"
    return env


def _imports(path: pathlib.Path) -> set[str]:
    tree = ast.parse(path.read_text(encoding="utf-8"))
    found: set[str] = set()
    for node in ast.walk(tree):
        if isinstance(node, ast.Import):
            found.update(alias.name for alias in node.names)
        elif isinstance(node, ast.ImportFrom):
            if node.level and node.module:
                found.add(f".{node.module}")
            elif node.level:
                found.update(f".{alias.name}" for alias in node.names)
            elif node.module:
                found.add(node.module)
    return found


def _top_level(path: pathlib.Path) -> set[str]:
    tree = ast.parse(path.read_text(encoding="utf-8"))
    names: set[str] = set()
    for node in tree.body:
        if isinstance(node, (ast.ClassDef, ast.FunctionDef, ast.AsyncFunctionDef)):
            names.add(node.name)
        elif isinstance(node, ast.Assign):
            names.update(t.id for t in node.targets if isinstance(t, ast.Name))
    return names


def test_command_does_not_know_instructions() -> None:
    """`command.py` 只依赖标准库：解析是纯函数，装配在 `interface`。"""
    stray = {name for name in _imports(KERNEL / "command.py") if name.startswith(".")}
    assert not stray, f"command.py 引了包内模块 {sorted(stray)}——会让 command⇄interface 成环"


def test_rows_does_not_know_the_gateway() -> None:
    """`rows.py` 只放行的形状：它不该 import `interface` / `api` / `server`。"""
    stray = _imports(KERNEL / "rows.py") & {".interface", ".api", ".server", ".serve"}
    assert not stray, f"rows.py 引了 {sorted(stray)}——渲染端会连带拉进后端"


def test_api_has_no_transport() -> None:
    """路由不碰 socket：`api.py` 不许出现 http.server / socket。"""
    stray = {
        name
        for name in _imports(KERNEL / "api.py")
        if name.split(".")[0] in {"http", "socket", "socketserver"}
    }
    assert not stray, f"api.py 引了传输层 {sorted(stray)}"


def test_server_does_not_own_the_entry_point() -> None:
    """入口只有 `serve.py` 一份：`server.py` 不许 import `serve`，也不许有 `main`。"""
    stray = _imports(KERNEL / "server.py") & {".serve"}
    assert not stray, "server.py 引了 serve——入口会变成两份"
    assert "main" not in _top_level(KERNEL / "server.py"), (
        "server.py 里还有 main()——它已经搬到 serve.py"
    )
    assert "main" in _top_level(KERNEL / "serve.py")


def test_served_entry_point_still_works() -> None:
    """`-m reassay.kernel` / `-m reassay.kernel.server` both reach serve.main."""
    import subprocess
    import sys

    server = (KERNEL / "server.py").read_text(encoding="utf-8")
    assert 'if __name__ == "__main__"' in server
    assert "reassay.kernel.serve" in server
    kernel_main = (KERNEL / "__main__.py").read_text(encoding="utf-8")
    assert "from .serve import main" in kernel_main
    for module in ("reassay.kernel", "reassay.kernel.server", "reassay.kernel.serve"):
        completed = subprocess.run(
            [sys.executable, "-m", module, "--help"],
            check=False,
            capture_output=True,
            text=True,
            # **子进程要能 import reassay**：取决于装没装过，而不是当前目录。
            # 变异沙箱 `mutants/` 里没有那层安装，于是 `--help` 返回 1，
            # 整轮 `failed to collect stats`（2026-11-05 实测）。显式给路径，
            # 两种环境都对——沙箱里 `ROOT` 就是沙箱自己，挂的是变异后的源码。
            env=_child_env(),
        )
        assert completed.returncode == 0, module
        assert "reassay-serve" in completed.stdout, module


def test_panel_does_not_talk_to_the_network() -> None:
    """`panel.ts` 是只读面板：不许 import `api.ts`，也不许调 fetch。"""
    if not WEB.is_dir():  # pragma: no cover — 只在变异沙箱里走这条
        # **没有前端源码就不判这一条**。它不是"通过"，是**这次查不了**：
        # 变异测试只带 Python 侧，`web/src` 不在沙箱里。跳过比让整轮没判决好，
        # 但绝不能静默算通过（`pytest.skip` 会明确记进 skipped 数）。
        pytest.skip("web/src 不在这份检出里：前端边界检查无从下手")
    source = (WEB / "panel.ts").read_text(encoding="utf-8")
    for banned in ('from "./api.js"', "fetch(", "XMLHttpRequest"):
        assert banned not in source, f"panel.ts 里出现了 {banned!r}"


def test_only_command_builds_command_text() -> None:
    """**前端唯一的输出**是 `command.ts`：别处不许拼 `write ` 前缀。"""
    offenders = [
        path.name
        for path in WEB.glob("*.ts")
        if path.name != "command.ts" and "`write ${" in path.read_text(encoding="utf-8")
    ]
    assert not offenders, f"这些文件自己拼了指令文本：{offenders}"
