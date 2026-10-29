"""步骤 7 的 OS 门：**可用就关进容器，不可用就拒绝执行。**"""

from __future__ import annotations

import os
from pathlib import Path

import pytest

from reassay.kernel import (
    AppContainerSandbox,
    AppContainerTimeout,
    AppContainerUnavailable,
    probe,
    profile_sid,
)

pytestmark = pytest.mark.skipif(os.name != "nt", reason="AppContainer 只在 Windows")


def test_probe_reports_a_fact() -> None:
    result = probe()

    assert result.available in (True, False)
    assert result.detail
    if result.available:
        assert result.sid is not None
        assert result.sid.startswith("S-1-15-2-")
    else:
        assert result.hresult != 0
        assert result.sid is None


def test_unavailable_sandbox_refuses_to_run() -> None:
    result = probe()
    if result.available:
        pytest.skip("本机 AppContainer 可用；拒绝路径不适用")

    with pytest.raises(AppContainerUnavailable) as caught:
        AppContainerSandbox()

    assert "HRESULT" in str(caught.value)
    assert "拒绝" in str(caught.value)
    assert caught.value.probe.hresult == result.hresult


def test_profile_name_length_is_bounded() -> None:
    from reassay.kernel.appcontainer import AppContainerError

    with pytest.raises(AppContainerError):
        profile_sid("x" * 65)


@pytest.mark.skipif(
    not probe().available, reason="本机 AppContainer 不可用"
)
def test_sandbox_runs_and_times_out(tmp_path: Path) -> None:
    sandbox = AppContainerSandbox(timeout=10)
    out = tmp_path / "out.txt"

    code = sandbox.run(["cmd.exe", "/c", "echo hello > out.txt"], cwd=tmp_path)
    assert code == 0
    assert out.read_text(encoding="utf-8").strip() == "hello"

    with pytest.raises(AppContainerTimeout):
        sandbox.run(
            [
                "cmd.exe",
                "/c",
                "for /l %i in (1,1,100000000) do @echo x > nul",
            ],
            cwd=tmp_path,
            timeout=0.3,
        )
