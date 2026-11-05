"""**模块级测试：`serve` 是命令行入口，不经过它就跑不到"本机怎么起一个能写的工作区"。**

## 为什么这一份不是又一组单元测试

`test_module_boundaries.py` 只做静态检查（谁 import 谁、入口是不是只有一份），
它**不启动任何东西**——所以 `serve.py` 在覆盖率上一直是 **0%**：单元测试从不
经过它，而它恰好是**唯一会写 `grants.jsonl` 的地方**。

那个函数叫 `bootstrap_grants`，注释写着 "Explicit flag only — never silent allow"。
一条"绝不静默放行"的承诺，如果只有注释没有测试，就等于没有：
它一旦改成"没有文件就顺手建一个"，**每个新状态目录都会自带一份写授权**，
而所有其他测试照样绿。

这里用**子进程**跑真入口，而不是 import 之后调 `main()`：
`serve.main` 会阻塞在 `server.wait()`，进程内调它等于挂住 pytest。
子进程也顺带证明"`python -m reassay.kernel.serve` 这条路真的通"。
"""

from __future__ import annotations

import json
import socket
import subprocess
import sys
from pathlib import Path

import pytest

from reassay.kernel import tools
from reassay.kernel.serve import _build_parser, bootstrap_grants


# ---------------------------------------------------------------- 参数表


def test_parser_requires_a_state_and_at_least_one_path() -> None:
    """**`--state` 与 `--paths` 都是必需的**：猜一个默认目录等于替用户选工作区。"""
    parser = _build_parser()
    with pytest.raises(SystemExit):
        parser.parse_args([])
    with pytest.raises(SystemExit):
        parser.parse_args(["--state", "s"])
    args = parser.parse_args(["--state", "s", "--paths", "docs"])
    assert args.paths == ["docs"]
    assert args.port == 0, "默认端口 0 = 让系统挑，不要占一个固定端口"
    assert args.open is False
    assert args.bootstrap_grants is False, "**默认不建授权**"


def test_paths_can_be_repeated() -> None:
    args = _build_parser().parse_args(
        ["--state", "s", "--paths", "docs", "--paths", "src"]
    )
    assert args.paths == ["docs", "src"]


def test_extra_origins_can_be_repeated() -> None:
    args = _build_parser().parse_args(
        ["--state", "s", "--paths", "d", "--allow-origin", "http://a", "--allow-origin", "http://b"]
    )
    assert args.allow_origin == ["http://a", "http://b"]


# ---------------------------------------------------------------- 引导授权


def test_bootstrap_writes_one_grant_per_mutating_capability(tmp_path: Path) -> None:
    """**只写会改世界的那些**：只读能力不需要授权，给它们发一条等于凭空多出权限。"""
    target = bootstrap_grants(tmp_path, ("docs",), subject="human:web")
    rows = [json.loads(line) for line in target.read_text(encoding="utf-8").splitlines()]
    mutating = {entry.capability for entry in tools.DEFAULT.all() if entry.mutates}
    assert {row["capability"] for row in rows} == mutating
    assert all(row["subject"] == "human:web" for row in rows)
    assert all(row["paths"] == ["docs"] for row in rows)
    assert all(row["issued_by"] == "human:bootstrap" for row in rows)


def test_bootstrap_never_overwrites_an_existing_grant_file(tmp_path: Path) -> None:
    """**已有授权就一个字节都不动**：重写会把用户撤掉的授权悄悄放回来。"""
    target = tmp_path / "grants.jsonl"
    target.write_text('{"sentinel": true}\n', encoding="utf-8")
    returned = bootstrap_grants(tmp_path, ("docs",), subject="human:web")
    assert returned == target
    assert target.read_text(encoding="utf-8") == '{"sentinel": true}\n'


def test_bootstrap_creates_the_state_directory(tmp_path: Path) -> None:
    nested = tmp_path / "a" / "b"
    bootstrap_grants(nested, ("docs",), subject="human:web")
    assert (nested / "grants.jsonl").exists()


def test_bootstrap_grant_ids_are_distinct(tmp_path: Path) -> None:
    """授权 id 撞了，`revoke <id>` 就会撤销不止一条。"""
    target = bootstrap_grants(tmp_path, ("docs",), subject="human:web")
    rows = [json.loads(line) for line in target.read_text(encoding="utf-8").splitlines()]
    assert len({row["grant_id"] for row in rows}) == len(rows)


def test_bootstrap_grant_ids_stay_machine_readable(tmp_path: Path) -> None:
    """主体里的冒号被换成连字符：id 是**引用键**，要能被一条指令原样写出来。"""
    target = bootstrap_grants(tmp_path, ("docs",), subject="human:web")
    rows = [json.loads(line) for line in target.read_text(encoding="utf-8").splitlines()]
    assert all(":" not in row["grant_id"] for row in rows)
    assert all(row["grant_id"].startswith("human-web-") for row in rows)


# ---------------------------------------------------------------- 真入口


def _free_port() -> int:
    with socket.socket() as probe:
        probe.bind(("127.0.0.1", 0))
        return int(probe.getsockname()[1])


def _wait_for(predicate, *, timeout: float = 20.0) -> bool:
    """等一个副作用出现。**轮询文件、不读子进程的 stdout**（那是块缓冲的）。"""
    import time

    deadline = time.monotonic() + timeout
    while time.monotonic() < deadline:
        if predicate():
            return True
        time.sleep(0.05)
    return False


def _run(*args: str, timeout: float = 30.0) -> subprocess.CompletedProcess[str]:
    return subprocess.run(
        [sys.executable, "-m", "reassay.kernel.serve", *args],
        capture_output=True,
        text=True,
        timeout=timeout,
        check=False,
        env=_child_env(),
    )


def _child_env() -> dict[str, str]:
    """子进程的环境：**把 `reassay` 的父目录挂到 `PYTHONPATH` 上**。

    ## 为什么不能光靠 `sys.executable`

    这个测试起的是**真子进程**。子进程能不能 `import reassay`，取决于
    **环境**而不是当前目录：在开发环境的 venv 里它是以可编辑模式安装的，
    所以能导；但在变异测试的 `mutants/` 沙箱里，那层安装关系不存在，
    于是 `python -m reassay.kernel.serve --help` 直接
    `ModuleNotFoundError: No module named 'reassay'`，返回 1。

    2026-11-05 实测：整包变异测试跑到收集统计这一步时，因为这个挂了
    （`failed to collect stats. runner returned 1`），**一个变异体都没判**。

    显式给出路径，这个测试就不再依赖"装没装过"——它对两种环境都对。
    """
    import os  # noqa: PLC0415

    env = dict(os.environ)
    root = Path(__file__).resolve().parents[1]
    src = str(root / "src")
    existing = env.get("PYTHONPATH", "")
    env["PYTHONPATH"] = src if not existing else f"{src}{os.pathsep}{existing}"
    return env


def test_help_speaks_the_program_name() -> None:
    """`--help` 要是 `reassay-serve`：三份入口（`-m reassay.kernel` /
    `-m reassay.kernel.server` / 这里）必须**自称同一个程序**。"""
    completed = _run("--help")
    assert completed.returncode == 0
    assert "reassay-serve" in completed.stdout
    assert "--bootstrap-grants" in completed.stdout


def test_missing_required_arguments_is_a_usage_error() -> None:
    completed = _run("--paths", "docs")
    assert completed.returncode == 2, "argparse 的用法错误码是 2，不是 1"
    assert "--state" in completed.stderr


def test_a_real_server_starts_and_says_where_it_is(tmp_path: Path) -> None:
    """**真起一个进程**：打印出 url / token / state 之后才等 Ctrl-C。

    端口用 `--port 0` 让系统挑，但**不去读它的 stdout**：子进程的 stdout 是管道
    时是块缓冲，`readline` 会一直等到进程退出——而它在等 Ctrl-C。所以这里
    等的是**副作用**（`server.json` 出现在状态目录里），那才是"起来了"的凭据。
    """
    state = tmp_path / "state"
    process = subprocess.Popen(
        [
            sys.executable,
            "-m",
            "reassay.kernel.serve",
            "--state",
            str(state),
            "--paths",
            "docs",
            "--port",
            "0",
        ],
        stdout=subprocess.DEVNULL,
        stderr=subprocess.DEVNULL,
        env=_child_env(),
    )
    try:
        recorded = _wait_for(lambda: (state / "server.json").exists())
        assert recorded, "服务起来了却没写下 server.json——前端拿不到 token"
        info = json.loads((state / "server.json").read_text(encoding="utf-8"))
        assert info.get("token"), info
        # 端口写在 `url` 里（那是前端真正用的东西），不是单独一个 `port` 字段。
        url = str(info.get("url", ""))
        assert "127.0.0.1" in url, info
        port = int(url.rsplit(":", 1)[-1])
        with socket.create_connection(("127.0.0.1", port), timeout=5):
            pass
    finally:
        process.terminate()
        try:
            process.wait(timeout=10)
        except subprocess.TimeoutExpired:  # pragma: no cover — 兜底
            process.kill()


def test_the_server_exits_cleanly_when_terminated(tmp_path: Path) -> None:
    """收到 Ctrl-C 要走 `finally` 里的 `shutdown()`，不是留一个端口不放。

    子进程被 `terminate()`（Windows 上是强制结束）时做不到优雅退出，所以这里
    只断言"它确实结束了，不会挂在那里"——挂住的服务会让下一次启动抢不到端口。
    """
    state = tmp_path / "state"
    process = subprocess.Popen(
        [
            sys.executable,
            "-m",
            "reassay.kernel.serve",
            "--state",
            str(state),
            "--paths",
            "docs",
            "--port",
            "0",
        ],
        stdout=subprocess.DEVNULL,
        stderr=subprocess.DEVNULL,
        env=_child_env(),
    )
    try:
        assert _wait_for(lambda: (state / "server.json").exists())
    finally:
        process.terminate()
    assert process.wait(timeout=15) is not None


def test_the_entry_point_bootstraps_grants_only_when_asked(tmp_path: Path) -> None:
    """**不带 `--bootstrap-grants` 就不写授权**，带了才写。

    但 `--bootstrap-grants` 会真的把服务起起来（然后等 Ctrl-C），所以这里只验
    前半句用子进程，后半句直接调那个纯函数——两条路读的是同一份实现。
    """
    state = tmp_path / "state"
    process = subprocess.Popen(
        [
            sys.executable,
            "-m",
            "reassay.kernel.serve",
            "--state",
            str(state),
            "--paths",
            "docs",
            "--port",
            "0",
        ],
        stdout=subprocess.DEVNULL,
        stderr=subprocess.DEVNULL,
    )
    try:
        _wait_for(lambda: (state / "grants.jsonl").exists() or process.poll() is not None)
    finally:
        process.terminate()
        try:
            process.wait(timeout=10)
        except subprocess.TimeoutExpired:  # pragma: no cover — 兜底
            process.kill()
    assert not (state / "grants.jsonl").exists(), "没给 flag 却建了授权 = 静默放行"

    bootstrap_grants(state, ("docs",), subject="human:web")
    assert (state / "grants.jsonl").exists()
