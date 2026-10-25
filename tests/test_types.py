"""``digest`` 的四条契约 + 长度契约。

**这个文件的存在本身就是一条判据**：

> 用户 2026-10-25：**"有任何漏测就是代码写的逻辑有问题。"**

上一版 ``digest`` 有 9 个存活变异体，全部围绕 ``json.dumps`` 的四个参数。
当时的解释是"往返测试杀不掉它们，因为两边同时变"。

**那个解释承认了逻辑问题**：``digest`` 定义了四种行为（键序无关、中文不转义、
紧凑、不可序列化回退），而**没有任何东西担保它们**。

这里给每个参数一条测试。**它们不是复述实现**——每条都断言一种
"如果坏了，快照就不可重放"的后果。
"""

from __future__ import annotations

import datetime as _dt
import dataclasses

import pytest

from myagi.types import DIGEST_CHARS, Snapshot, digest


# ------------------------------------------------------ 契约 1：键序无关
def test_key_order_does_not_matter() -> None:
    """``sort_keys=True``。

    反例：若 ``sort_keys`` 为 ``None``（mutmut 的变体），
    ``{"a":1,"b":2}`` 与 ``{"b":2,"a":1}`` 在 Python 3.7+ 保持插入顺序，
    json 输出不同 → 指纹不同 → **同一个快照换构造顺序就换了身份**。
    """
    a = digest({"a": 1, "b": 2})
    b = digest({"b": 2, "a": 1})
    assert a == b, "键序影响了指纹——快照将不可重放"


def test_nested_key_order_does_not_matter() -> None:
    """嵌套字典同样键序无关——只测顶层会漏掉 ``sort_keys`` 的递归性质。"""
    a = digest({"outer": {"x": 1, "y": 2}, "z": 3})
    b = digest({"z": 3, "outer": {"y": 2, "x": 1}})
    assert a == b


# ------------------------------------------------ 契约 2：中文不转义
def test_non_ascii_is_not_escaped() -> None:
    """``ensure_ascii=False``。

    反例：``ensure_ascii=None``（mutmut 变体）会让中文变成 ``\\u4e2d``。
    指纹仍然"一致"，但它是**用转义形态定义的**——
    这意味着指纹依赖 "是否转义" 这个与内容无关的选择。
    更实际的风险：同一份内容，一个库转义、一个不转义，指纹就对不上。

    这里的断言方式是**直接检查字节形态**，因为那条契约就是这个。
    """
    import hashlib
    import json

    payload = {"名": "值"}

    # 不转义时为真 UTF-8 中文；转义时为 ASCII 转义序列
    compact_unscaped = json.dumps(
        payload, sort_keys=True, ensure_ascii=False, separators=(",", ":"), default=str
    )
    assert "名" in compact_unscaped, "中文被转义了——指纹将依赖 locale"

    expected = hashlib.sha256(compact_unscaped.encode("utf-8")).hexdigest()[:DIGEST_CHARS]
    assert digest(payload) == expected


# -------------------------------------------------- 契约 3：紧凑无空格
def test_separators_are_compact() -> None:
    """``separators=(",", ":")``。

    不加这一条，json 默认用 ``", "`` 和 ``": "``——
    空格参与指纹。Python 改默认分隔符、或换一个实现，指纹全变。
    """
    a = digest({"a": 1, "b": [1, 2]})
    # 用"带空格"的形态算一遍，两者必须不同，否则说明 separators 没生效
    import hashlib
    import json

    spaced = json.dumps(
        {"a": 1, "b": [1, 2]}, sort_keys=True, ensure_ascii=False, default=str
    )
    assert a != hashlib.sha256(spaced.encode("utf-8")).hexdigest()[:DIGEST_CHARS]


# -------------------------------------- 契约 4：不可序列化的回退到 str
def test_unserialisable_falls_back_to_str() -> None:
    """``default=str``。

    反例：``default=None``（mutmut 变体）会让 ``json.dumps`` **抛 TypeError**。
    记录面要写时间戳、写枚举、写任何非 JSON 原生类型，
    一次抛错就是**一条记录写不进去**。

    这条测试的价值：它断言的是"能写进去"，不是"写成什么"。
    """
    payload = {1: {2, 3}, 4: (5, 6)}  # set 与 tuple 都不是 JSON 原生
    result = digest(payload)
    assert len(result) == DIGEST_CHARS  # 没抛，且长度对


def test_datetime_does_not_crash_digest() -> None:
    """真实场景：条目里带时间。"""
    stamp = _dt.datetime(2026, 10, 25, 15, 0, 0)
    assert len(digest({"at": stamp})) == DIGEST_CHARS


# ------------------------------------------------------- 长度是一份契约
def test_digest_length_is_a_contract() -> None:
    """**唯一**断言长度的地方（用户 2026-10-25 关于"常量分支"的处理方式）。

    ``Ref`` / ``Snapshot`` 假设指纹定长。这条断言担保的就是那条假设。

    **为什么这不是"把实现抄进测试"**：
    它不检查方法名、不检查算法、不检查输入怎么来的——
    它只检查"任何输入产出的指纹长度恒为 ``DIGEST_CHARS``"。
    改 ``[:32]`` 为别的值会让这条失败，**而那条改动确实破坏了 ``Ref`` 的前提**。
    """
    for payload in (None, {}, {"a": 1}, "字符串", 12345, [1, 2, 3]):
        assert len(digest(payload)) == DIGEST_CHARS


def test_frozen_dataclass_is_digestible() -> None:
    """记录面的类型都是 frozen dataclass——``digest`` 必须能吃它们。"""
    s = Snapshot(tick=1, io_digest="abc", workspace="myagi", read_seq=0)
    assert len(digest(s)) == DIGEST_CHARS
    assert len(digest(dataclasses.asdict(s))) == DIGEST_CHARS
