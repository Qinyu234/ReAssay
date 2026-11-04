"""**令牌完整性级别的回归测试**：一个写错常量就崩整个进程的调用。

## 这个 bug 是什么

`_integrity_rid` 用的是 `GetTokenInformation`，信息类要 `TokenIntegrityLevel`。
常量表里它是 **25**，而代码写成了 **18**——那是 `TokenSessionId`。

后果不是"取不到"，是**崩进程**：

```text
GetTokenInformation(token, 18, …)   → 返回 4 字节的会话 id
ctypes.cast(buffer, POINTER(_TOKEN_MANDATORY_LABEL)).contents
                                     → Label.Sid 是垃圾指针
GetSidSubAuthorityCount(garbage)     → Windows fatal exception: access violation
```

Python 层接不住这个异常，**整个测试进程当场死掉**——2026-11-04 实测：
`test_kernel_appcontainer.py` 在**收集阶段**就崩了，整套测试根本无法启动。

## 所以这里钉两件事

1. **常量的值**：25 是 `TokenIntegrityLevel`，18 是 `TokenSessionId`。
   这条断言看起来傻，但它就是那个 bug 的唯一形状——改回去立刻红。
2. **真实取值**：本机进程必然是 Medium(4096) 或更高，绝不可能是 `None`
   （取不到说明 SID 路径又坏了）。
3. **0 个子权限不减一**：`count - 1` 在 0 时读越界，同样崩进程。
"""

from __future__ import annotations

import ctypes
import os

import pytest

from reassay.kernel import appcontainer as ac

windows_only = pytest.mark.skipif(os.name != "nt", reason="只有 Windows 有令牌")


def test_the_integrity_class_is_25_not_18() -> None:
    """**25 = `TokenIntegrityLevel`；18 = `TokenSessionId`。**

    写 18 不会报错，会静默地把一个 4 字节整数当成 SID 结构体去解引用，
    然后在 `GetSidSubAuthorityCount` 里崩掉整个进程。
    """
    assert ac._TOKEN_INTEGRITY_LEVEL == 25  # noqa: SLF001 — 钉的就是这个常量
    assert ac._TOKEN_INTEGRITY_LEVEL != 18  # noqa: SLF001 — 18 是 TokenSessionId


@windows_only
def test_the_current_process_has_a_real_integrity_level() -> None:
    """本机进程的完整性级别**必须取得到**，且是个已知的 RID。

    取到 `None` 说明 SID 路径又坏了（这是静默降级：`probe()` 会把
    "不知道完整性"当成"不可用"，看起来像环境问题而不是代码问题）。
    """
    rid = ac._integrity_rid(ac._apis())  # noqa: SLF001
    assert rid is not None
    # Low(0x1000=4096) / Medium(0x2000=8192) / High(0x3000=12288) / System(0x4000)
    assert rid in {0x1000, 0x2000, 0x3000, 0x4000}, hex(rid)


@windows_only
def test_probe_never_crashes_and_always_explains_itself() -> None:
    """`probe()` 要么可用、要么给出**具体理由**——不允许"崩掉"这种结局。"""
    result = ac.probe()
    assert isinstance(result.available, bool)
    if not result.available:
        # 拒绝也要说清楚：哪一步、什么 HRESULT。
        assert result.detail.strip() != ""
        assert "HRESULT" in result.detail or "不是 Windows" in result.detail


def test_a_zero_sub_authority_count_is_refused_not_subtracted() -> None:
    """**`count - 1` 在 0 时读越界**：分支必须在减一之前挡住。

    这是一个纯逻辑断言（不需要 Windows）：`_integrity_rid` 里
    `if sub_authorities <= 0: return None` 必须排在
    `GetSidSubAuthority(..., sub_authorities - 1)` 之前。
    用源码顺序钉住——因为一旦顺序反了，测试进程会崩，而不是红。
    """
    import inspect

    source = inspect.getsource(ac._integrity_rid)  # noqa: SLF001
    guard = source.index("sub_authorities <= 0")
    call = source.index("GetSidSubAuthority(")
    assert guard < call, "0 个子权限的守卫必须排在 GetSidSubAuthority 之前"


def _code_only(fn) -> str:
    """只留可执行的源码行：**去掉注释与文档字符串**。

    不去掉的话，函数文档里提到的 `GetSidSubAuthority` 会被当成"调用点"，
    顺序断言就变成在比两处文字的位置——那测的是文档排版，不是代码。
    """
    import ast
    import inspect

    tree = ast.parse(inspect.getsource(fn).strip())
    node = tree.body[0]
    # 丢掉函数体第一条（文档字符串）
    if (
        node.body
        and isinstance(node.body[0], ast.Expr)
        and isinstance(node.body[0].value, ast.Constant)
        and isinstance(node.body[0].value.value, str)
    ):
        node.body = node.body[1:]
    return ast.unparse(node)


def test_the_sid_pointer_is_checked_before_use() -> None:
    """**SID 指针要先判空**：后面两个 API 都不检查它。"""
    source = _code_only(ac._integrity_rid)  # noqa: SLF001
    check = source.index("not sid")
    first_use = source.index("GetSidSubAuthorityCount")
    assert check < first_use


def test_the_label_struct_matches_the_sid_and_attributes_shape() -> None:
    """`_TOKEN_MANDATORY_LABEL` 就是 `_SID_AND_ATTRIBUTES`：**只有一个字段**。

    结构体定义错了，`ctypes.cast` 读出来的 `Sid` 也会是垃圾。
    """
    label = ac._TOKEN_MANDATORY_LABEL  # noqa: SLF001
    assert [name for name, _ in label._fields_] == ["Label"]
    label_type = dict(label._fields_)["Label"]
    assert label_type is ac._SID_AND_ATTRIBUTES  # noqa: SLF001
    # Sid 是**指针**（c_void_p），不是内联数组：内联的话 ctypes.cast 会读错。
    sid_type = dict(ac._SID_AND_ATTRIBUTES._fields_)["Sid"]  # noqa: SLF001
    assert sid_type is ctypes.c_void_p
