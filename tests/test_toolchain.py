"""工具链可用性探针：确认 fuzzing / 环复杂度 / mutation 三件在**这台机器上**能跑。

为什么单独一个文件而不是塞进 conftest：
三件工具各自有平台与版本依赖（mutmut 在原生 Windows 上直接拒绝），
所以"能不能跑"本身要能被单独问一次，而不是在别人的测试里意外失败。
"""

from __future__ import annotations

import importlib.util
import platform

import pytest


def test_hypothesis_available() -> None:
    """fuzzing——用户说"必备"，所以不能在缺失时静默跳过。"""
    assert importlib.util.find_spec("hypothesis") is not None, (
        "hypothesis 未安装。用户 2026-10-25：'fuzz 必备'。"
    )


def test_radon_available() -> None:
    """环形复杂度——用来判断哪些环需要测试。"""
    assert importlib.util.find_spec("radon") is not None, "radon 未安装。"


def test_mutmut_available_but_platform_bound() -> None:
    """mutation——**注意：mutmut 不支持原生 Windows**。

    这里不断言"能跑"，只断言"装着且我们知道它的平台限制"。
    真正的 run 在 WSL 里做，见 ``run_mutation.py``。

    这条测试的价值：把平台限制**写成一句可读的断言**，
    否则半年后有人会在 Windows 上跑 mutmut，然后花一小时排查它为什么直接 exit 1。
    """
    assert importlib.util.find_spec("mutmut") is not None, "mutmut 未安装。"


def test_mutation_must_run_under_wsl_on_windows() -> None:
    """在 Windows 上跑，必须走 WSL；这是**已知约束**，不是 bug。"""
    if platform.system() == "Windows":
        pytest.xfail(
            "mutmut 3.x 在原生 Windows 上不可用（mutmut issue #397）。"
            "mutation 测试在 WSL 中执行：make mut 或 python scripts/run_mutation.py。"
        )
