"""``sandbox``：**第二层边界**。

调研结论（`docs/architecture/research/external-practice.md` §9.5.5）：
我们只有``check_touch`` 这一层进程内围栏，等价于 DSH 的 ``fs-sandbox``。
DSH 之所以安全，是因为它下面还压着一层 ``bash-sandbox``。

本文件测的就是那第二层——**它是"拒绝"还是"放行"，以及拒绝时绝不裸跑**。
"""

from __future__ import annotations

import pytest

from reassay.sandbox import (
    Backend,
    NoBackend,
    SandboxMode,
    SandboxUnavailableError,
    enforce,
)


def _echo(command: str, mode: str, root: str) -> str:
    return f"confined[{mode}]({command})"


def _backend(**kwargs: object) -> Backend:
    return Backend(name="echo", confine_cmd=_echo, **kwargs)  # type: ignore[arg-type]


# ----------------------------------------------------------------- 模式


def test_three_modes_are_the_only_modes() -> None:
    assert SandboxMode.ALL == ("read-only", "workspace-write", "danger-full-access")


def test_mode_check_accepts_known_modes() -> None:
    for mode in SandboxMode.ALL:
        assert SandboxMode.check(mode) == mode


def test_mode_check_rejects_typo_loudly() -> None:
    """**拼错要当场报错，不能静默降级。**

    DSH："无效的配置模式会在插件加载时被拒绝，因此拼写错误会导致显式报错，
    而不是静默改变策略。"
    """
    with pytest.raises(ValueError):
        SandboxMode.check("workspace-writ")


def test_mode_check_rejects_empty() -> None:
    with pytest.raises(ValueError):
        SandboxMode.check("")


# ------------------------------------------------------- 唯一免后端的模式


def test_danger_full_access_passes_through() -> None:
    """**显式无约束，不是回退。**"""
    assert enforce("rm -rf /", mode=SandboxMode.DANGER_FULL_ACCESS, root=".") == "rm -rf /"


def test_danger_full_access_ignores_backend() -> None:
    """给了后端也不用——``danger`` 是绕过，不是"更宽的 profile"。"""
    assert (
        enforce(
            "x", mode=SandboxMode.DANGER_FULL_ACCESS, root=".", backend=_backend(full=True)
        )
        == "x"
    )


def test_danger_full_access_still_validates_name() -> None:
    """模式名仍然要合法——``danger`` 不是"绕过校验"的借口。"""
    with pytest.raises(ValueError):
        enforce("x", mode="danger", root=".")


# ---------------------------------------------------------- 没有后端时


def test_no_backend_refuses_read_only() -> None:
    with pytest.raises(SandboxUnavailableError):
        enforce("x", mode=SandboxMode.READ_ONLY, root=".")


def test_no_backend_refuses_workspace_write() -> None:
    with pytest.raises(SandboxUnavailableError):
        enforce("x", mode=SandboxMode.WORKSPACE_WRITE, root=".")


def test_default_backend_is_no_backend() -> None:
    """不传后端 = 没有后端，**不是"随便找个默认"**。"""
    with pytest.raises(SandboxUnavailableError):
        enforce("x", mode=SandboxMode.WORKSPACE_WRITE, root=".")


def test_no_backend_message_names_the_way_out() -> None:
    with pytest.raises(SandboxUnavailableError) as exc:
        enforce("x", mode=SandboxMode.READ_ONLY, root=".")
    assert SandboxMode.DANGER_FULL_ACCESS in str(exc.value)


def test_no_backend_class_is_itself_a_backend() -> None:
    """``NoBackend`` 是一个**显式的后端**，不是一个会被漏掉的 ``None`` 分支。"""
    assert NoBackend().name == "none"
    assert NoBackend().full is False
    with pytest.raises(SandboxUnavailableError):
        NoBackend().confine("x", SandboxMode.READ_ONLY, ".")


def test_no_backend_refuses_unknown_mode_first() -> None:
    """未知模式在**碰后端之前**就报错。"""
    with pytest.raises(ValueError):
        enforce("x", mode="nope", root=".", backend=NoBackend())


# ------------------------------------------------------------ 有后端时


def test_backend_confines_the_command() -> None:
    out = enforce(
        "ls", mode=SandboxMode.WORKSPACE_WRITE, root="/w", backend=_backend()
    )
    assert out == "confined[workspace-write](ls)"


def test_backend_receives_mode_and_root() -> None:
    seen: list[tuple[str, str, str]] = []

    def spy(command: str, mode: str, root: str) -> str:
        seen.append((command, mode, root))
        return command

    enforce(
        "ls", mode=SandboxMode.READ_ONLY, root="/w", backend=Backend(name="s", confine_cmd=spy)
    )
    assert seen == [("ls", "read-only", "/w")]


def test_backend_confine_failure_is_unavailable() -> None:
    """后端自己抛错 → **仍然是"不可用"，不是"放行"**。"""

    def broken(command: str, mode: str, root: str) -> str:
        raise SandboxUnavailableError("坏了")

    backend = Backend(name="broken", confine_cmd=broken)
    with pytest.raises(SandboxUnavailableError):
        enforce("x", mode=SandboxMode.READ_ONLY, root=".", backend=backend)


def test_backend_returning_non_string_is_unavailable() -> None:
    """后端返回了不是命令的东西 → 不能当命令用。"""

    def weird(command: str, mode: str, root: str) -> str:
        return None  # type: ignore[return-value]

    backend = Backend(name="weird", confine_cmd=weird)
    with pytest.raises(SandboxUnavailableError):
        enforce("x", mode=SandboxMode.READ_ONLY, root=".", backend=backend)


def test_backend_without_callable_confine_is_unavailable() -> None:
    backend = Backend(name="empty", confine_cmd=None)
    with pytest.raises(SandboxUnavailableError):
        backend.confine("x", SandboxMode.READ_ONLY, ".")


# ------------------------------------------------------- 强制执行完整度


def test_backend_reports_full_or_partial() -> None:
    """DSH 把它叫"强制执行完整度"，消费方**必须能看见**它。

    "``partial`` 表示活动后端或较旧的内核 ABI 只管辖子集……
    需要绝对边界的消费方可以拒绝或向上暴露它们。"

    所以我们把它做成数据，**不是文档里的一句话**。
    """
    assert _backend(full=True).full is True
    assert _backend().full is False


def test_partial_backend_still_confines() -> None:
    """``partial`` 仍然强制——只是它管辖的集合小一些。**不外推成"等于没强制"**。"""
    out = enforce(
        "ls", mode=SandboxMode.WORKSPACE_WRITE, root="/w", backend=_backend(full=False)
    )
    assert out == "confined[workspace-write](ls)"
