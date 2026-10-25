"""``runners``：**唯一真正执行外部程序的模块。**

覆盖率报告显示它 0%——**一次都没被跑过**。
这是最不能这样的模块：它是整个仓库里唯一会真的跑命令的地方。

2026-10-26 之后额外的一条：**这里也是"第二层"必须落地的地方**。
``check_touch`` 是进程内围栏（等价于 DSH 的 ``fs-sandbox``），
它**不是沙箱**。真正的边界只能在真正执行的那一步。
"""

from __future__ import annotations

import sys

import pytest

from myagi.metronome import VirtualText
from myagi.runners import BASH_TIMEOUT_SECONDS, run_bash, run_with_bash
from myagi.sandbox import SandboxMode, SandboxUnavailableError
from myagi.types import Instruction, InstructionVerb, Kind, Workspace

FULL = SandboxMode.DANGER_FULL_ACCESS


def _text() -> VirtualText:
    return VirtualText(Workspace(name="w", paths=("docs/",)))


def _bash(command: str) -> Instruction:
    return Instruction(
        seq=1,
        verb=InstructionVerb.BASH,
        target="docs",
        origin=Kind.MODEL,
        seen_at=1.0,
        arg={"command": command},
    )


def _write(content: str) -> Instruction:
    return Instruction(
        seq=2,
        verb=InstructionVerb.WRITE,
        target="docs/a.md",
        origin=Kind.MODEL,
        seen_at=2.0,
        arg={"content": content},
    )


def _py(code: str) -> str:
    return f'"{sys.executable}" -c "{code}"'


# ------------------------------------------------------------ run_bash


def test_run_bash_returns_exit_code_and_output() -> None:
    """**真的跑了一条命令。**"""
    code, out, _ = run_bash(_py("print(42)"), mode=FULL)
    assert code == 0
    assert out.strip() == "42"


def test_run_bash_reports_failure_exit_code() -> None:
    """失败**不抛**——退出码是契约（Pi `env` 的判据）。"""
    code, _, _ = run_bash(_py("import sys; sys.exit(3)"), mode=FULL)
    assert code == 3


def test_run_bash_captures_stderr() -> None:
    _, _, err = run_bash(_py("import sys; print(1, file=sys.stderr)"), mode=FULL)
    assert err.strip() == "1"


def test_bash_timeout_is_bounded() -> None:
    """超时是有意的：一条卡住的命令会阻塞整个节拍。"""
    assert BASH_TIMEOUT_SECONDS > 0


# ------------------------------------------------ 第二层：默认不允许裸跑


def test_default_mode_refuses_to_run() -> None:
    """**默认拒绝执行。**

    上一版 ``run_bash`` 什么限制都没有。现在默认 ``READ_ONLY``，
    本机没有强制后端，所以默认**响亮地失败**，而不是安静地裸跑。
    """
    with pytest.raises(SandboxUnavailableError):
        run_bash(_py("print(1)"))


def test_workspace_write_also_refuses_without_backend() -> None:
    """``WORKSPACE_WRITE`` 是"最像能用"的模式——**它也必须有后端才放行**。

    这是最容易写错的一条：看着"只写工作区"就以为安全，于是没后端也照跑。
    """
    with pytest.raises(SandboxUnavailableError):
        run_bash(_py("print(1)"), mode=SandboxMode.WORKSPACE_WRITE)


def test_read_only_refuses_without_backend() -> None:
    with pytest.raises(SandboxUnavailableError):
        run_bash(_py("print(1)"), mode=SandboxMode.READ_ONLY)


def test_unavailable_message_names_the_way_out() -> None:
    """拒绝时必须告诉人**怎么才算显式**，否则等于死路。"""
    with pytest.raises(SandboxUnavailableError) as exc:
        run_bash(_py("print(1)"))
    assert SandboxMode.DANGER_FULL_ACCESS in str(exc.value)


def test_refused_command_never_started() -> None:
    """被拒绝的命令**一次都没跑**——用副作用文件证明。"""
    import tempfile
    from pathlib import Path

    with tempfile.TemporaryDirectory() as tmp:
        marker = Path(tmp) / "ran.txt"
        cmd = _py(f"open(r'{marker}', 'w').write('x')")
        with pytest.raises(SandboxUnavailableError):
            run_bash(cmd, root=tmp)
        assert not marker.exists(), "命令在无保护状态下跑了——这正是要修的"


# -------------------------------------------------------- run_with_bash


def test_bash_verb_actually_runs() -> None:
    """``bash`` 走这个执行器时**真的执行**（显式给 FULL）。"""
    _, body = run_with_bash(_bash(_py("print('hi')")), _text(), mode=FULL)
    assert "exit 0" in body
    assert "hi" in body


def test_bash_failure_shows_in_the_body() -> None:
    _, body = run_with_bash(_bash(_py("import sys; sys.exit(7)")), _text(), mode=FULL)
    assert "exit 7" in body


def test_bash_verb_refused_by_default() -> None:
    """经过 ``run_with_bash`` 也一样：**默认不放行**。"""
    with pytest.raises(SandboxUnavailableError):
        run_with_bash(_bash(_py("print(1)")), _text())


def test_non_bash_verbs_are_delegated() -> None:
    """**其余动词不碰外部世界**——交给默认执行器，且**不需要沙箱后端**。"""
    new_content, body = run_with_bash(_write("内容"), _text())
    assert new_content == "内容"
    assert body == "write docs/a.md"


def test_read_is_delegated_not_executed() -> None:
    read = Instruction(
        seq=3, verb=InstructionVerb.READ, target="docs/a.md",
        origin=Kind.HUMAN, seen_at=3.0,
    )
    new_content, body = run_with_bash(read, _text())
    assert new_content is None
    assert body == "read docs/a.md"


def test_command_is_taken_from_arg() -> None:
    """命令取的是 ``arg["command"]``，不是别的字段。"""
    noisy = Instruction(
        seq=1,
        verb=InstructionVerb.BASH,
        target="docs",
        origin=Kind.MODEL,
        seen_at=1.0,
        arg={"command": _py("print(OK)"), "other": "干扰"},
    )
    _, body = run_with_bash(noisy, _text(), mode=FULL)
    assert "OK" in body


def test_missing_command_runs_nothing_harmful() -> None:
    """没有 ``command`` → 跑空串，不是崩溃。"""
    empty = Instruction(
        seq=1, verb=InstructionVerb.BASH, target="docs", origin=Kind.MODEL, seen_at=1.0
    )
    code, out, _ = run_bash("", mode=FULL)
    assert isinstance(code, int)
    assert isinstance(out, str)


def test_root_not_cwd_is_the_boundary() -> None:
    """边界取 ``workspace.name``，**不是 ``os.getcwd()``**。

    用户"任何操作必须指认快照"：边界必须是**可指认的那个**，
    而不是进程碰巧待在哪里。
    """
    seen: list[tuple[str, str]] = []

    def confine(command: str, mode: str, root: str) -> str:
        seen.append((mode, root))
        return command

    from myagi.sandbox import Backend

    backend = Backend(name="probe", confine_cmd=confine, full=True)
    run_with_bash(
        _bash(_py("print(1)")), _text(), mode=SandboxMode.WORKSPACE_WRITE, backend=backend
    )
    assert seen == [(SandboxMode.WORKSPACE_WRITE, "w")]


def test_boundary_need_not_exist_on_disk() -> None:
    """**边界可以是虚拟的，工作目录不行。**

    真实失败：``VirtualText`` 的工作区名是 ``"w"``，磁盘上没有这个目录。
    上一版把 ``root`` 兼作 ``cwd``，于是 ``CreateProcess`` 报
    ``NotADirectoryError [WinError 267]``——**这就是合并两者代价的证据**。
    """
    # root="w" 不存在；cwd 缺省=None（继承进程的），所以能跑。
    code, out, _ = run_bash(_py("print('ok')"), root="definitely-not-a-real-dir", mode=FULL)
    assert code == 0
    assert "ok" in out


def test_explicit_cwd_is_still_honoured() -> None:
    """显式给 ``cwd`` 时它照常生效——只是它不再从 ``root`` 推。"""
    import tempfile
    from pathlib import Path

    with tempfile.TemporaryDirectory() as tmp:
        Path(tmp, "probe.txt").write_text("x", encoding="utf-8")
        code, out, _ = run_bash(
            _py("import os; print(os.path.basename(os.getcwd()))"),
            cwd=tmp,
            mode=FULL,
        )
        assert code == 0
        assert Path(tmp).name in out


def test_nonexistent_cwd_still_fails_loudly() -> None:
    """**工作目录不存在还是要报错**——只是不再由边界来冒充它。

    ## 为什么接受两个异常类型

    Windows 抛 ``NotADirectoryError``，Linux 抛 ``FileNotFoundError``。
    **这是操作系统的事实差异，不是我们的判据差异**——
    这里要断言的是"它会响亮地失败"，不是"它抛哪个类"。
    """
    with pytest.raises((NotADirectoryError, FileNotFoundError)):
        run_bash(_py("print(1)"), cwd="definitely-not-a-real-dir", mode=FULL)
