"""**授权层的 edge 测试**：`grants.jsonl` 是**人手可以改的文件**。

## 为什么这一层特别要 edge

授权表不是内核写出来的记录，它是**输入**——人可以编辑、别的程序可以写、
可以写一半、可以写坏。所以它每一条校验都是一道"别让权限凭空出现"的闸：

```text
缺字段        → 拒绝整个文件（不是跳过这一行）
未知字段      → 拒绝（拼错的字段名不会被静默忽略）
到期早于签发  → 拒绝
空路径        → 拒绝（空 grant 等于没有授权，但写下来会误导）
坏 JSON       → 点名第几行
```

**宁可整个文件打不开，也不要带着半份授权启动**：少一行授权的后果是"被拒"，
多一行假授权的后果是"越权"。

同时钉住 `Capability` 与 `covers` 的边界——它们是判定层最里面的两个函数。
"""

from __future__ import annotations

import json
from pathlib import Path

import pytest

from reassay.kernel.grants import (
    Capability,
    CapabilityRegistry,
    Denial,
    Denied,
    Grant,
    GrantFileError,
    GrantLedger,
    GrantLog,
    InvalidGrant,
    UnknownCapability,
)

NOW = 1000.0


def _grant(**overrides: object) -> Grant:
    fields: dict[str, object] = {
        "grant_id": "g-1",
        "subject": "human:test",
        "capability": "write",
        "version": 1,
        "paths": ("docs",),
        "issued_by": "human:admin",
        "issued_at": 0.0,
        "expires_at": 10_000.0,
    }
    fields.update(overrides)
    return Grant(**fields)  # type: ignore[arg-type]


# ---------------------------------------------------------------- Grant 构造


@pytest.mark.parametrize(
    "overrides,message",
    [
        ({"grant_id": ""}, "grant_id"),
        ({"subject": ""}, "subject"),
        ({"issued_by": ""}, "subject"),
        ({"expires_at": 0.0}, "有效期"),
        ({"max_cost": -1}, "预算"),
        ({"paths": ()}, "路径"),
    ],
)
def test_a_malformed_grant_is_refused_at_construction(
    overrides: dict[str, object], message: str
) -> None:
    """**发的时候就打回**，不能等调用时才发现。"""
    with pytest.raises(ValueError, match=message):
        _grant(**overrides)


def test_a_grant_path_is_normalized(tmp_path: Path) -> None:
    """路径在构造期就规范化并排序——判定时不再做第二次解释。"""
    grant = _grant(paths=("./docs/", "docs/sub"))
    assert grant.paths == ("docs", "docs/sub")


# ---------------------------------------------------------------- Capability


@pytest.mark.parametrize(
    "kwargs,message",
    [
        ({"name": "Write"}, "不合法"),
        ({"name": "1write"}, "不合法"),
        ({"version": 0}, "版本"),
        ({"observes": True, "mutates": True, "inverse": "write"}, "只能取一"),
        # `observes` 与 `mutates` 互斥这条**先**触发，所以 priced 那条用
        # 一个只观察、不计费矛盾的能力来测。
        ({"observes": True, "priced": True, "mutates": False, "inverse": None}, "计费"),
        ({"mutates": True, "inverse": None}, "逆元"),
        ({"inverse": ""}, "逆元名"),
        ({"scope": ("../escape",)}, "无法规范化"),
    ],
)
def test_a_malformed_capability_is_refused(kwargs: dict[str, object], message: str) -> None:
    base: dict[str, object] = {"name": "write", "version": 1, "mutates": True, "inverse": "write"}
    base.update(kwargs)
    with pytest.raises(ValueError, match=message):
        Capability(**base)  # type: ignore[arg-type]


def test_the_registry_refuses_a_duplicate_version() -> None:
    """同一 `(名字, 版本)` 只能登记一次：**版本号就是行为的身份**。"""
    registry = CapabilityRegistry()
    capability = Capability(name="write", version=1, mutates=True, inverse="write")
    registry.register(capability)
    with pytest.raises(ValueError, match="已登记"):
        registry.register(capability)


def test_the_registry_names_an_unknown_capability_clearly() -> None:
    registry = CapabilityRegistry()
    with pytest.raises(UnknownCapability, match="没有登记"):
        registry.get("ghost")
    registry.register(Capability(name="write", version=1, mutates=True, inverse="write"))
    with pytest.raises(UnknownCapability, match="没有版本"):
        registry.get("write", 9)


# ---------------------------------------------------------------- covers


def test_covers_checks_subject_first() -> None:
    denial = _grant().covers(
        subject="model:x", capability="write", version=1,
        path="docs/a.md", cost=0, now=NOW, snapshot=None,
    )
    assert denial is Denial.SUBJECT_MISMATCH


def test_covers_checks_version() -> None:
    """**版本要匹配**：`write@1` 的授权不覆盖 `write@2`。"""
    denial = _grant().covers(
        subject="human:test", capability="write", version=2,
        path="docs/a.md", cost=0, now=NOW, snapshot=None,
    )
    assert denial is Denial.NO_GRANT


def test_covers_refuses_before_the_issue_time() -> None:
    """**先做后批**与先批后做分得开：签发之前不生效。"""
    denial = _grant(issued_at=5_000.0, expires_at=9_000.0).covers(
        subject="human:test", capability="write", version=1,
        path="docs/a.md", cost=0, now=1_000.0, snapshot=None,
    )
    assert denial is Denial.NOT_YET


def test_covers_refuses_at_and_after_expiry() -> None:
    grant = _grant(issued_at=0.0, expires_at=1_000.0)
    for moment in (1_000.0, 1_000.1):
        denial = grant.covers(
            subject="human:test", capability="write", version=1,
            path="docs/a.md", cost=0, now=moment, snapshot=None,
        )
        assert denial is Denial.EXPIRED


def test_covers_checks_snapshot_pinning_both_ways() -> None:
    """指认了快照的 grant：别的快照不行，**不给快照也不行**。"""
    pinned = _grant(snapshot="a" * 32)
    wrong = pinned.covers(
        subject="human:test", capability="write", version=1,
        path="docs/a.md", cost=0, now=NOW, snapshot="b" * 32,
    )
    assert wrong is Denial.SNAPSHOT_MISMATCH
    missing = pinned.covers(
        subject="human:test", capability="write", version=1,
        path="docs/a.md", cost=0, now=NOW, snapshot=None,
    )
    assert missing is Denial.SNAPSHOT_MISMATCH


def test_covers_is_a_prefix_match_not_a_substring_match() -> None:
    """`docs` 覆盖 `docs/a.md`，**不覆盖** `docsx/a.md`。"""
    grant = _grant(paths=("docs",))
    inside = grant.covers(
        subject="human:test", capability="write", version=1,
        path="docs/a.md", cost=0, now=NOW, snapshot=None,
    )
    outside = grant.covers(
        subject="human:test", capability="write", version=1,
        path="docsx/a.md", cost=0, now=NOW, snapshot=None,
    )
    assert inside is Denial.NONE
    assert outside is Denial.OUT_OF_SCOPE


def test_covers_checks_cost_last() -> None:
    grant = _grant(max_cost=10)
    over = grant.covers(
        subject="human:test", capability="write", version=1,
        path="docs/a.md", cost=11, now=NOW, snapshot=None,
    )
    at_limit = grant.covers(
        subject="human:test", capability="write", version=1,
        path="docs/a.md", cost=10, now=NOW, snapshot=None,
    )
    assert over is Denial.OVER_COST
    assert at_limit is Denial.NONE


# ---------------------------------------------------------------- 台账判定


def _ledger(*grants: Grant) -> GrantLedger:
    registry = CapabilityRegistry()
    registry.register(Capability(name="write", version=1, mutates=True, inverse="write"))
    ledger = GrantLedger(registry)
    for grant in grants:
        ledger.issue(grant)
    return ledger


def test_authorize_refuses_a_negative_cost() -> None:
    ledger = _ledger(_grant())
    with pytest.raises(InvalidGrant, match="不能为负"):
        ledger.authorize(
            subject="human:test",
            capability=Capability(name="write", version=1, mutates=True, inverse="write"),
            path="docs/a.md", cost=-1, now=NOW, snapshot=None,
        )


def test_authorize_refuses_a_path_it_cannot_normalize() -> None:
    ledger = _ledger(_grant())
    capability = Capability(name="write", version=1, mutates=True, inverse="write")
    with pytest.raises(Denied) as caught:
        ledger.authorize(
            subject="human:test", capability=capability,
            path="../escape", cost=0, now=NOW, snapshot=None,
        )
    assert caught.value.denial is Denial.OUT_OF_SCOPE


def test_authorize_refuses_a_capability_that_does_not_match_the_registry() -> None:
    """**声明与登记不符**就是能力本身不可信。"""
    ledger = _ledger(_grant())
    rogue = Capability(name="write", version=1, mutates=True, inverse="write", scope=("docs",))
    with pytest.raises(Denied) as caught:
        ledger.authorize(
            subject="human:test", capability=rogue,
            path="docs/a.md", cost=0, now=NOW, snapshot=None,
        )
    assert caught.value.denial is Denial.UNKNOWN_CAPABILITY


def test_a_revoked_grant_is_not_usable(tmp_path: Path) -> None:
    ledger = _ledger(_grant())
    ledger.revoke("g-1", at=0.0)
    capability = Capability(name="write", version=1, mutates=True, inverse="write")
    with pytest.raises(Denied) as caught:
        ledger.authorize(
            subject="human:test", capability=capability,
            path="docs/a.md", cost=0, now=NOW, snapshot=None,
        )
    assert caught.value.denial is Denial.REVOKED


# ---------------------------------------------------------------- 授权文件

def _grant_json(**overrides: object) -> str:
    row = _grant().to_json()
    row.update(overrides)
    return json.dumps(row)


def test_a_grant_file_loads(tmp_path: Path) -> None:
    path = tmp_path / "grants.jsonl"
    path.write_text(_grant_json() + "\n", encoding="utf-8")
    log = GrantLog(path)
    assert [item.grant_id for item in log.load()] == ["g-1"]


def test_a_grant_file_with_broken_json_is_refused(tmp_path: Path) -> None:
    path = tmp_path / "grants.jsonl"
    path.write_text("{oops\n", encoding="utf-8")
    with pytest.raises(GrantFileError, match=":1"):
        GrantLog(path).load()


def test_a_grant_file_with_a_non_object_row_is_refused(tmp_path: Path) -> None:
    path = tmp_path / "grants.jsonl"
    path.write_text("[]\n", encoding="utf-8")
    with pytest.raises(GrantFileError):
        GrantLog(path).load()


def test_a_grant_missing_a_field_names_it(tmp_path: Path) -> None:
    """**缺字段整个文件打不开**：带着半份授权启动，权限就是猜的。"""
    row = _grant().to_json()
    del row["subject"]
    path = tmp_path / "grants.jsonl"
    path.write_text(json.dumps(row) + "\n", encoding="utf-8")
    with pytest.raises(GrantFileError, match="subject"):
        GrantLog(path).load()


def test_a_grant_with_an_unknown_field_is_refused(tmp_path: Path) -> None:
    """拼错的字段名不能被静默忽略。"""
    path = tmp_path / "grants.jsonl"
    path.write_text(_grant_json(admin=True) + "\n", encoding="utf-8")
    with pytest.raises(GrantFileError, match="未知字段"):
        GrantLog(path).load()


def test_a_grant_whose_paths_are_not_a_list_is_refused(tmp_path: Path) -> None:
    path = tmp_path / "grants.jsonl"
    path.write_text(_grant_json(paths="docs") + "\n", encoding="utf-8")
    with pytest.raises(GrantFileError, match="paths"):
        GrantLog(path).load()


def test_a_revocation_with_broken_json_is_refused(tmp_path: Path) -> None:
    """**撤销文件坏了一行，整份授权表打不开。**

    解析发生在 `load()` 里（`_read_revocations`），不是 `revocations()`——
    后者只是把已经解析好的行交出来。
    """
    grants = tmp_path / "grants.jsonl"
    grants.write_text(_grant_json() + "\n", encoding="utf-8")
    revocations = tmp_path / "revocations.jsonl"
    revocations.write_text('{"grant_id": "g-1"\n', encoding="utf-8")

    with pytest.raises(GrantFileError, match="不是合法 JSON"):
        GrantLog(grants, revocations).load()


def test_a_revocation_without_an_id_is_refused(tmp_path: Path) -> None:
    grants = tmp_path / "grants.jsonl"
    grants.write_text(_grant_json() + "\n", encoding="utf-8")
    revocations = tmp_path / "revocations.jsonl"
    revocations.write_text(json.dumps({"at": 1.0}) + "\n", encoding="utf-8")

    with pytest.raises(GrantFileError, match="grant_id"):
        GrantLog(grants, revocations).load()


def test_a_revocation_without_a_time_is_refused(tmp_path: Path) -> None:
    grants = tmp_path / "grants.jsonl"
    grants.write_text(_grant_json() + "\n", encoding="utf-8")
    revocations = tmp_path / "revocations.jsonl"
    revocations.write_text(json.dumps({"grant_id": "g-1"}) + "\n", encoding="utf-8")

    with pytest.raises(GrantFileError, match="at"):
        GrantLog(grants, revocations).load()


def test_a_revocation_for_an_unknown_grant_is_refused(tmp_path: Path) -> None:
    """撤销一条**不存在**的授权：**报错**，不是静默忽略。

    这是刻意的严格：撤销文件若指向一个表里没有的 id，说明"授权"和
    "撤销"两份数据已经对不上（有人删了行、或者撤销写错了 id）。
    静默放过的话，一次写错的撤销会看起来"成功"了，而那条授权其实还活着。
    """
    grants = tmp_path / "grants.jsonl"
    grants.write_text(_grant_json() + "\n", encoding="utf-8")
    revocations = tmp_path / "revocations.jsonl"
    revocations.write_text(
        json.dumps({"grant_id": "ghost", "at": 1.0}) + "\n", encoding="utf-8"
    )

    with pytest.raises(GrantFileError, match="不存在"):
        GrantLog(grants, revocations).load()


def test_a_missing_grant_file_is_an_empty_table(tmp_path: Path) -> None:
    """**没有文件等于没有授权**——默认拒绝，不是默认放行。"""
    assert GrantLog(tmp_path / "nope.jsonl").load() == ()
