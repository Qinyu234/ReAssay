"""**模型后端的 wire 记录 / 回放 seam**：不接 provider 也要能证明的四件事。

这个文件不联网，一次都不。所有"模型可用"都是**进程内造出来的假下游**——
真 provider 由人类定（[04-design](../../docs/04-design.md) §9 预检 Q4），
而这里要比的是记录、回放、对不上、记账这四件事的语义：

| 要证明的 | 用例 |
|---|---|
| ① 记录可序列化、可按内容寻址 | `test_round_trip_*` / `test_record_is_content_addressed_*` |
| ② 回放**不发任何下游调用** | `test_replay_never_touches_the_downstream` |
| ③ 对不上就显式报错，不换一份顶上 | `test_replay_*mismatch*` |
| ④ 事实链只放落点，能按指纹找回来 | `test_fact_records_the_wire_*` |
| ⑤ `model-replay` 变体 | `test_model_replay_variant_*` |

③ 是价值第 2 项（可信度）在模型这一侧的落点：
**宁可说"对不上"，不要给一个看起来干净的假结果。**
"""

from __future__ import annotations

import json
from pathlib import Path

import pytest

from reassay.kernel.facts import FactKind, FactLog
from reassay.kernel.modelwire import (
    CONTRACT,
    CallingClient,
    Message,
    ModelCall,
    ModelExchange,
    ModelReply,
    Pairing,
    RecordReplayClient,
    ReplayMismatch,
    Transcript,
    default_transcript,
    export_pairings,
    fact_payload,
    find_for_call,
    parameters_of,
    pairings,
    read_model_calls,
    replay_live,
    replay_recorded,
    request_fingerprint,
)
from reassay.kernel.objects import MemoryObjectStore, UnknownObject
from reassay.kernel.session import Source

WHOM = "model:test"
AT = 1_000.0


# ---------------------------------------------------------------- 假下游


class FakeDownstream:
    """**进程内的假模型**。它不发请求，只数自己被叫了几次。"""

    def __init__(self, text: str = "hello", *, model: str = "fake-1") -> None:
        self.text = text
        self.model = model
        self.calls: list[ModelCall] = []

    def send(self, call: ModelCall) -> ModelReply:
        self.calls.append(call)
        return ModelReply(
            text=self.text,
            raw=json.dumps({"choices": [{"text": self.text}]}, ensure_ascii=False),
            tokens_in=len(call.messages),
            tokens_out=len(self.text),
            model=self.model,
            finish_reason="stop",
        )


def _call(
    *,
    model: str = "fake-1",
    messages: tuple[Message, ...] = (Message(role="user", content="hi"),),
    parameters: dict[str, object] | None = None,
    checkpoint: str | None = "snap-1",
) -> ModelCall:
    return CallingClient(subject=WHOM).call(
        messages,
        model=model,
        parameters=parameters if parameters is not None else {"temperature": 0.2},
        checkpoint=checkpoint,
    )


def _record(
    fake: FakeDownstream | None = None, *, call: ModelCall | None = None
) -> tuple[Transcript, ModelExchange]:
    """录一条，返回记录库与那条记录。**整个过程中只有一次假下游调用。**"""
    transcript = Transcript(MemoryObjectStore())
    client = RecordReplayClient(
        transcript=transcript,
        downstream=fake if fake is not None else FakeDownstream(),
        at=AT,
    )
    request = call if call is not None else _call()
    client.send(request)
    (exchange,) = tuple(client._index[request.fingerprint])  # noqa: SLF001
    return transcript, exchange


# ================================================================ ① 记录


def test_round_trip_preserves_the_record() -> None:
    """存进去再读出来，**每个字段都一样**。"""
    _, exchange = _record()
    again = ModelExchange.from_bytes(exchange.to_bytes())
    assert again == exchange


def test_reply_keeps_the_raw_wire_alongside_the_text() -> None:
    """**原件与解析结果都要留**：`raw` 是 wire JSON，`text` 是当时交回去的那段。"""
    _, exchange = _record(FakeDownstream("早上好"))
    assert exchange.reply.text == "早上好"
    assert json.loads(exchange.reply.raw)["choices"][0]["text"] == "早上好"
    # 参数与模型名都在记录里，不是靠"再调一次"重建。
    assert exchange.request.model == "fake-1"
    assert exchange.request.parameters == (("temperature", 0.2),)
    assert exchange.request.messages == (Message("user", "hi"),)


def test_wire_format_is_exact() -> None:
    """**键名与值逐一对掉**（手写期望，不经 `from_json`）。

    只做 round-trip 时，键名拼错两边一起错——往返仍然通过
    （tests/README §7.2 记的第一类系统性漏测）。
    """
    _, exchange = _record()
    blob = json.loads(exchange.to_bytes().decode("utf-8"))
    assert blob == {
        "contract": CONTRACT,
        "fingerprint": exchange.request.fingerprint,
        "request_fingerprint": exchange.request.request_fingerprint,
        "checkpoint": "snap-1",
        "request": {
            "model": "fake-1",
            "messages": [{"role": "user", "content": "hi"}],
            "parameters": {"temperature": 0.2},
            "checkpoint": "snap-1",
        },
        "reply": {
            "text": "hello",
            "raw": '{"choices": [{"text": "hello"}]}',
            "tokens_in": 1,
            "tokens_out": 5,
            "model": "fake-1",
            "finish_reason": "stop",
        },
        "replayed": False,
        "at": AT,
    }


def test_record_is_content_addressed_and_deterministic(tmp_path: Path) -> None:
    """**同一份记录两次得到同一个地址**；换个落盘目录也还是那个地址。

    内容寻址一旦"每次都是新地址"，回放就永远命不中——而它不会报错，
    只会静默地变成一次"没记录"。所以这条要按字节验。
    """
    transcript_a, exchange = _record()
    transcript_b, other = _record()
    blob_a = transcript_a.record(exchange)
    blob_b = transcript_b.record(exchange)
    assert blob_a == blob_b
    # 同一输入、同一条消息，两次录制产出的字节完全相同 → 同一地址。
    assert exchange.to_bytes() == other.to_bytes()
    # 落盘版本用同一个对象库公式，所以地址跨越"内存/磁盘"也一致。
    on_disk = Transcript.open(tmp_path / "model_calls")
    assert on_disk.record(exchange) == blob_a
    assert on_disk.load(blob_a) == exchange


def test_transcript_refuses_to_load_a_missing_record() -> None:
    """**取不到就抛**：不猜、不构造一条空记录。"""
    transcript = Transcript(MemoryObjectStore())
    with pytest.raises(UnknownObject):
        transcript.load("f" * 40)


def test_record_with_a_tampered_fingerprint_is_rejected() -> None:
    """记录里的 `fingerprint` 是冗余的——读的时候**重算并核对**。

    与对象库"读取时重新算 id，对不上就是库坏了"同一条纪律：
    被改过的记录不能被当成"当时那一份"。
    """
    _, exchange = _record()
    row = exchange.to_json()
    row["fingerprint"] = "0" * 64
    with pytest.raises(ValueError, match="fingerprint 对不上"):
        ModelExchange.from_json(row)


def test_record_bytes_that_are_not_json_are_rejected() -> None:
    with pytest.raises(ValueError, match="不是一条合法的模型调用记录"):
        ModelExchange.from_bytes(b"\xff not json")


def test_a_call_must_have_a_model_name() -> None:
    """空模型名的调用无法回放（它对不上任何记录），所以在构造时就拒绝。"""
    with pytest.raises(ValueError, match="必须有模型名"):
        ModelCall(model="  ", messages=(Message("user", "hi"),))


def test_parameters_must_be_ordered_so_the_fingerprint_is_stable() -> None:
    """同样的参数、不同的写法 → **同一个指纹**；乱序的元组**直接拒**。"""
    a = _call(parameters={"temperature": 0.2, "max_tokens": 10})
    b = _call(parameters={"max_tokens": 10, "temperature": 0.2})
    assert a.fingerprint == b.fingerprint
    with pytest.raises(ValueError, match="排好序"):
        ModelCall(
            model="fake-1",
            messages=(Message("user", "hi"),),
            parameters=(("temperature", 0.2), ("max_tokens", 10)),
        )


def test_parameters_reject_nested_shapes() -> None:
    """嵌套结构的参数会让"是不是同一个"取决于键序细节，指纹不承担这个风险。"""
    with pytest.raises(ValueError, match="必须是字符串/数字/布尔/None"):
        parameters_of({"tools": {"a": 1}})


def test_duplicate_parameters_are_rejected() -> None:
    with pytest.raises(ValueError, match="重复键"):
        ModelCall(
            model="fake-1",
            messages=(Message("user", "hi"),),
            parameters=(("t", 1), ("t", 2)),
        )


# ================================================================ 指纹


def test_fingerprint_spec_matches_hand_computed_value() -> None:
    """指纹是**一份唯一写法**的 sha256。手算一遍钉住它的契约。"""
    import hashlib

    body = {
        "model": "fake-1",
        "messages": [{"role": "user", "content": "hi"}],
        "parameters": {"temperature": 0.2},
    }
    canonical = json.dumps(
        body, sort_keys=True, ensure_ascii=False, separators=(",", ":")
    )
    expected = hashlib.sha256(canonical.encode("utf-8")).hexdigest()
    assert (
        request_fingerprint(
            messages=(Message("user", "hi"),),
            model="fake-1",
            parameters={"temperature": 0.2},
        )
        == expected
    )


@pytest.mark.parametrize(
    "changed",
    [
        {"model": "fake-2"},
        {"messages": (Message("user", "hi!"),)},
        {"messages": (Message("system", "hi"),)},
        {"parameters": {"temperature": 0.7}},
    ],
    ids=["model", "content", "role", "parameter"],
)
def test_fingerprint_changes_when_the_request_changes(changed: dict[str, object]) -> None:
    """**请求的任一项变了，指纹必须变**——否则回放会拿错记录。"""
    base = {"model": "fake-1", "messages": (Message("user", "hi"),), "parameters": {"temperature": 0.2}}
    other: dict[str, object] = {**base, **changed}
    assert request_fingerprint(**base) != request_fingerprint(**other)  # type: ignore[arg-type]


def test_content_fingerprint_ignores_the_checkpoint_but_the_replay_key_does_not() -> None:
    """**两个指纹分工**：内容指纹回答"是不是同一个问题"，回放键还要求同一起点。

    CIEL 的 Assumption A.2 要 state-sufficient：同一个问题在两条不同历史上
    是两个不同的键——否则两条历史的同名调用会撞在一起，配对就不成立。
    """
    first = _call(checkpoint="snap-1")
    second = _call(checkpoint="snap-2")
    assert first.request_fingerprint == second.request_fingerprint
    assert first.fingerprint != second.fingerprint


def test_a_call_without_a_checkpoint_only_matches_another_without_one() -> None:
    """没钉世界的调用**不会**碰巧命中一个钉了世界的记录。"""
    pinned = _call(checkpoint="snap-1")
    loose = _call(checkpoint=None)
    assert loose.request_fingerprint == pinned.request_fingerprint
    assert loose.fingerprint != pinned.fingerprint
    # 键与内容相同时，键就是内容指纹（没有世界可混进去）。
    assert loose.fingerprint == loose.request_fingerprint


def test_fingerprint_keeps_repeated_messages() -> None:
    """两条一样的消息仍是两条：**去重会改变请求**。"""
    once = _call(messages=(Message("user", "hi"),))
    twice = _call(messages=(Message("user", "hi"), Message("user", "hi")))
    assert once.fingerprint != twice.fingerprint


# ================================================================ ② 回放不碰下游


def test_replay_never_touches_the_downstream() -> None:
    """**回放零请求**：即使给了下游，`sent` 也必须是 0。

    这是"不再花推理费"在代码里的唯一落点。信注释没用——这里数的是调用次数。
    """
    fake = FakeDownstream()
    transcript, exchange = _record(fake)
    assert len(fake.calls) == 1  # 录制那一次

    spy = FakeDownstream("不该被叫到")
    client = RecordReplayClient(
        transcript=transcript, replay=True, downstream=spy, at=AT
    )
    client.remember(exchange)
    reply = client.send(exchange.request)

    assert reply.text == "hello"
    assert spy.calls == []
    assert client.sent == 0
    assert client.replayed == 1


def test_replay_replays_the_exact_bytes_recorded() -> None:
    """交回去的是**当时那一份**，不是"现在再解析一遍 raw"的近似值。"""
    transcript, exchange = _record(FakeDownstream("原样"))
    client = replay_recorded([exchange])
    reply = client.send(exchange.request)
    assert reply == exchange.reply
    assert reply.raw == exchange.reply.raw


def test_replay_recorded_needs_no_transcript_dir() -> None:
    """`replay_recorded` 只吃内存里的记录：**不给它文件系统**，也就没有第二答案。"""
    _, exchange = _record()
    client = replay_recorded([exchange])
    assert client.replayed == 0  # 还没问
    assert client.send(exchange.request).text == "hello"


def test_recording_mode_requires_a_downstream() -> None:
    """没有下游就没有东西可录——**拒绝构造**，而不是录一条空回复。"""
    with pytest.raises(ValueError, match="必须给 downstream"):
        RecordReplayClient(transcript=Transcript(MemoryObjectStore()), replay=False)


# ================================================================ ③ 对不上就报


def test_replay_without_a_record_raises_instead_of_calling_downstream() -> None:
    """**没记录 → 抛**，不是"那就问一次模型"。后者会让回放悄悄变成重算。"""
    spy = FakeDownstream()
    client = RecordReplayClient(
        transcript=Transcript(MemoryObjectStore()),
        replay=True,
        downstream=spy,
        at=AT,
    )
    with pytest.raises(ReplayMismatch) as caught:
        client.send(_call())
    assert caught.value.reason == "no_record"
    assert "回放不允许重新取" in caught.value.detail
    assert spy.calls == []


@pytest.mark.parametrize(
    ("changed", "fragment"),
    [
        ({"model": "other-model"}, "模型不同"),
        ({"messages": (Message("user", "bye"),)}, "content 不同"),
        ({"messages": (Message("assistant", "hi"),)}, "role 不同"),
        ({"messages": (Message("user", "hi"), Message("user", "hi"))}, "消息条数不同"),
        ({"parameters": {"temperature": 0.9}}, "参数 'temperature' 不同"),
        ({"parameters": {"temperature": 0.2, "top_p": 1.0}}, "参数集合不同"),
    ],
    ids=["model", "content", "role", "count", "parameter", "parameter-set"],
)
def test_replay_reports_which_field_does_not_match(
    changed: dict[str, object], fragment: str
) -> None:
    """**告警要说清是哪一项不同**，别让人去逐字段目测。

    这些情况都落进 `no_record`（指纹不同 → 没有记录），但错误消息里必须点名
    那一处不一致。这里用"同指纹、不同请求"的手工记录来逼出逐字段比对——
    这正是 `_difference` 存在的理由：指纹只回答"一样不一样"，
    而告警要回答"哪里不一样"。
    """
    recorded = _call()
    exchange = ModelExchange(
        request=recorded, reply=ModelReply(text="hello"), at=AT
    )
    client = replay_recorded([exchange])

    different: dict[str, object] = {
        "model": "fake-1",
        "messages": (Message("user", "hi"),),
        "parameters": {"temperature": 0.2},
        **changed,
    }
    request = _call(**different)  # type: ignore[arg-type]
    # 先确认它确实换了指纹：没有记录 → `no_record`。
    with pytest.raises(ReplayMismatch) as no_record:
        client.send(request)
    assert no_record.value.reason == "no_record"

    # 再把手写的记录挂在**新指纹**下面，逼出逐字段比对这条路。
    index_client = replay_recorded([])
    index_client._index[request.fingerprint] = [exchange]  # noqa: SLF001
    with pytest.raises(ReplayMismatch) as mismatched:
        index_client.send(request)
    assert mismatched.value.reason == "request_mismatch"
    assert fragment in mismatched.value.detail
    assert "不许拿另一份记录顶上" in mismatched.value.detail


def test_replay_refuses_a_record_that_was_itself_replayed() -> None:
    """**回放复述祖先**：命中的记录若是在回放里录的，链就成环了，必须拒。"""
    replayed = ModelExchange(
        request=_call(), reply=ModelReply(text="again"), replayed=True, at=AT
    )
    index_client = replay_recorded([])
    index_client._index[replayed.request.fingerprint] = [replayed]  # noqa: SLF001
    with pytest.raises(ReplayMismatch) as caught:
        index_client.send(replayed.request)
    assert caught.value.reason == "mode_mismatch"
    assert "成环" in caught.value.detail


def test_the_last_record_for_a_fingerprint_wins() -> None:
    """同一个问题问了两次：**按调用顺序取最后一次**，不是按存储顺序。"""
    first = ModelExchange(request=_call(), reply=ModelReply(text="v1"), at=AT)
    second = ModelExchange(request=_call(), reply=ModelReply(text="v2"), at=AT + 1)
    client = replay_recorded([first, second])
    assert client.send(first.request).text == "v2"


def test_replay_mismatch_is_not_swallowed_by_the_caller_contract() -> None:
    """`ReplayMismatch` **不是** `ValueError`：它不能被当成"请求不合法"吞掉。

    与 `NotReproducible` / `ReplayDivergence` 同一档——它说的是"历史不可信"，
    不是"你参数写错了"。
    """
    assert not issubclass(ReplayMismatch, ValueError)


# ================================================================ ④ 事实链


def test_fact_records_the_wire_and_can_be_found_by_fingerprint() -> None:
    """事实里记**落点**（`wire`）与指纹；`find_for_call` 按指纹把它找回来。"""
    transcript = Transcript(MemoryObjectStore())
    facts = FactLog()
    who = CallingClient(subject=WHOM)
    call = _call()
    reply = who.ask(
        RecordReplayClient(
            transcript=transcript, downstream=FakeDownstream(), at=AT
        ),
        call,
        facts=facts,
    )
    (fact,) = facts.entries()
    assert fact.kind is FactKind.MODEL_CALL
    assert fact.subject == WHOM
    assert fact.snapshot == "snap-1"
    found = find_for_call(facts.entries(), fingerprint=call.fingerprint)
    assert found is not None
    _, wire = found
    # **落点能取回原件**，而且就是刚才那一份。
    assert transcript.load(wire).reply == reply


def test_fact_falls_back_to_a_placeholder_snapshot() -> None:
    """没钉 checkpoint 时事实给占位 `-`。**不编一条快照 id**——编出来的会碰巧对上别人的链。"""
    transcript = Transcript(MemoryObjectStore())
    facts = FactLog()
    who = CallingClient(subject=WHOM)
    who.ask(
        RecordReplayClient(transcript=transcript, downstream=FakeDownstream(), at=AT),
        _call(checkpoint=None),
        facts=facts,
    )
    (fact,) = facts.entries()
    assert fact.snapshot == "-"
    payload = json.loads(fact.payload)
    assert payload["checkpoint"] is None


def test_fact_payload_shape_is_exact() -> None:
    """事实 `payload` 的键**手写一遍**钉住：它是回放读的那一侧。"""
    payload = json.loads(
        fact_payload(
            fingerprint="f" * 64,
            wire="a" * 40,
            model="fake-1",
            tokens_in=3,
            tokens_out=4,
            replayed=False,
            checkpoint="snap-1",
        )
    )
    assert payload == {
        "fingerprint": "f" * 64,
        "wire": "a" * 40,
        "model": "fake-1",
        "tokens_in": 3,
        "tokens_out": 4,
        "replayed": False,
        "checkpoint": "snap-1",
    }


def test_replay_live_reads_the_blob_the_facts_point_at(tmp_path: Path) -> None:
    """**按事实回放**：`wire` 指向的记录从落盘记录库取回，再按指纹交付。

    这是 `_pin_observations` 那条路——事实说"当时用的是这一份"，
    回放就去取这一份，不去问当前模型。
    """
    transcript = Transcript.open(tmp_path / "model_calls")
    facts = FactLog()
    who = CallingClient(subject=WHOM)
    call = _call()
    who.ask(
        RecordReplayClient(transcript=transcript, downstream=FakeDownstream(), at=AT),
        call,
        facts=facts,
    )
    (fact,) = facts.entries()

    client = replay_live(transcript, facts.entries(), at=AT)
    assert client.send(call).text == "hello"

    # 换个进程也一样：记录在盘上，事实在盘上。
    reread = read_model_calls(_write_facts(tmp_path, fact))
    assert len(reread) == 1
    again = replay_live(Transcript.open(tmp_path / "model_calls"), reread, at=AT)
    assert again.send(call).text == "hello"


def test_replay_live_reports_a_record_that_is_gone(tmp_path: Path) -> None:
    """事实指着一个**取不到**的落点：`no_record`，不是"那就是空回答"。"""
    facts = FactLog()
    facts.append(
        kind=FactKind.MODEL_CALL,
        subject=WHOM,
        snapshot="snap-1",
        trace_id="t",
        payload=fact_payload(
            fingerprint="f" * 64,
            wire="b" * 40,
            model="fake-1",
            tokens_in=None,
            tokens_out=None,
            replayed=False,
        ),
        at=AT,
    )
    transcript = Transcript.open(tmp_path / "model_calls")
    with pytest.raises(ReplayMismatch) as caught:
        replay_live(transcript, facts.entries(), at=AT)
    assert caught.value.reason == "no_record"
    assert "取不到" in caught.value.detail


def test_find_for_call_ignores_other_kinds_and_takes_the_latest() -> None:
    """只认 `MODEL_CALL`；同指纹取**最后一条**（那是有序历史里的"最近一次"）。"""
    lines = [
        {"kind": "observation", "payload": json.dumps({"fingerprint": "f" * 64})},
        {"kind": "model_call", "payload": json.dumps({"fingerprint": "f" * 64, "wire": "1" * 40})},
        {"kind": "model_call", "payload": json.dumps({"fingerprint": "g" * 64, "wire": "2" * 40})},
        {"kind": "model_call", "payload": json.dumps({"fingerprint": "f" * 64, "wire": "3" * 40})},
    ]
    path = _write_rows(line for line in lines)
    assert find_for_call(read_model_calls(path), fingerprint="f" * 64) == (
        FactKind.MODEL_CALL,
        "3" * 40,
    )
    assert find_for_call(read_model_calls(path), fingerprint="nope") is None


def test_read_model_calls_skips_broken_lines(tmp_path: Path) -> None:
    """一条写了一半的行不该让整条历史读不出来——跳过它，回放会显式报"没记录"。"""
    path = _write_raw(
        '{"kind": "model_call", "payload": "{}"}\nnot json\n\n[1,2]\n'
    )
    assert len(read_model_calls(path)) == 1


def test_default_transcript_lives_under_the_state_dir(tmp_path: Path) -> None:
    """记录**跟着历史走**：默认库在父线状态目录下，于是回放只有一个答案。"""

    class FakeGateway:
        state_dir = tmp_path / "state"

    transcript = default_transcript(FakeGateway())
    assert transcript.directory == tmp_path / "state" / "model_calls"
    with pytest.raises(ValueError, match="没有 state_dir"):
        default_transcript(object())


# ================================================================ ⑤ 变体


def test_model_replay_variant_is_registered_and_says_what_becomes_true() -> None:
    """**变体必须自己说清它证明了什么**：一句话，人手能读懂。"""
    from reassay.kernel.variants import find, names

    assert "model-replay" in names()
    variant = find("model-replay")
    assert variant.capability == "model"
    assert "不发任何请求" in variant.documented
    assert "父线" in variant.documented


def test_model_replay_variant_answers_without_a_downstream(tmp_path: Path) -> None:
    """换上它之后：**模型这一步零请求**，交回的是父线记下的那一份。

    没有 gateway、没有客户端、没有网络——只有事实文件与记录库。
    """
    from reassay.kernel.variants import resolve

    root = tmp_path / "state"
    transcript = Transcript.open(root / "model_calls")
    facts = FactLog()
    who = CallingClient(subject=WHOM)
    command = "model ask:build"
    checkpoint = _context(root, command=command).base_snapshot
    call = who.call(
        (Message("user", command),),
        model="model",
        parameters=None,
        checkpoint=checkpoint,
    )
    who.ask(
        RecordReplayClient(transcript=transcript, downstream=FakeDownstream("答复"), at=AT),
        call,
        facts=facts,
    )
    _dump_facts(root / "facts.jsonl", facts)

    handler = resolve("model-replay", _never_called)
    result = handler(_context(root, command=command))
    assert result.data == "答复".encode("utf-8")
    assert "replayed by variant model-replay" in result.detail


def test_model_replay_variant_raises_when_the_parent_never_answered(tmp_path: Path) -> None:
    """父线没记过这个请求 → **显式抛**，不是交回一份空的或原实现的回答。"""
    from reassay.kernel.variants import resolve

    root = tmp_path / "state"
    root.mkdir()
    handler = resolve("model-replay", _never_called)
    with pytest.raises(ReplayMismatch) as caught:
        handler(_context(root, command="model ask:never-asked"))
    assert caught.value.reason == "no_record"


def test_model_replay_variant_refuses_another_checkpoint(tmp_path: Path) -> None:
    """父线在**另一个**快照上答过同一个问题 → `checkpoint_mismatch`。

    CIEL 的 Assumption A.2 要 state-sufficient：配对必须从同一个 checkpoint 出发。
    拿另一条历史上的回答顶上，配对的两条臂就不同源了。
    """
    from reassay.kernel.variants import resolve

    root = tmp_path / "state"
    transcript = Transcript.open(root / "model_calls")
    facts = FactLog()
    command = "model ask:build"
    who = CallingClient(subject=WHOM)
    who.ask(
        RecordReplayClient(transcript=transcript, downstream=FakeDownstream(), at=AT),
        who.call((Message("user", command),), model="model", checkpoint="other-snap"),
        facts=facts,
    )
    _dump_facts(root / "facts.jsonl", facts)

    handler = resolve("model-replay", _never_called)
    with pytest.raises(ReplayMismatch) as caught:
        handler(_context(root, command=command))
    assert caught.value.reason == "checkpoint_mismatch"
    assert "other-snap" in caught.value.detail


def test_model_replay_variant_without_a_state_dir_is_explicit() -> None:
    """没有状态目录就没有父线可读——**报出来**，不是静默退回原实现。"""
    from reassay.kernel.variants import resolve

    handler = resolve("model-replay", _never_called)
    with pytest.raises(ReplayMismatch) as caught:
        handler(_context(None, command="model ask:x"))
    assert caught.value.reason == "no_record"
    assert "状态目录" in caught.value.detail


# ================================================================ ⑥ CIEL 配对记录


def _pair(factual_reply: str = "答", *, checkpoint: str = "snap-1") -> tuple[ModelExchange, ModelExchange]:
    """录一条 factual，再回放出一条 intervention。**两者同源。**

    回答本身带上一段**只属于这一次录制**的文本，好让两个 "同一个问题" 的
    factual 不会因为 `at` 相同而变成**同一条记录**（同一条记录的回放自然是同一个答案）。
    """
    call = _call(checkpoint=checkpoint, messages=(Message("user", factual_reply),))
    factual = ModelExchange(
        request=call, reply=FakeDownstream(factual_reply).send(call), at=AT
    )
    client = replay_recorded([factual])
    intervention = ModelExchange(
        request=call, reply=client.send(call), replayed=True, at=AT + 1
    )
    return factual, intervention


def test_a_pairing_has_the_four_fields_ciel_needs() -> None:
    """`checkpoint` / `factual` / `intervention` / 同源判据——**四样都在**。"""
    factual, intervention = _pair()
    pairing = Pairing.from_records(factual, intervention)
    assert pairing.checkpoint == "snap-1"
    assert pairing.factual == factual
    assert pairing.intervention == intervention
    assert pairing.same_checkpoint and pairing.same_request and pairing.replay_reused
    assert pairing.valid
    assert pairing.content_changed is False


def test_pairing_wire_format_is_exact() -> None:
    """配对记录的键**手写一遍**：它是以后接 CIEL 的 `Γ̃^pair` 时的格式承诺。"""
    factual, intervention = _pair()
    blob = json.loads(Pairing.from_records(factual, intervention).to_bytes())
    assert set(blob) == {
        "checkpoint",
        "factual",
        "intervention",
        "same_checkpoint",
        "same_request",
        "replay_reused",
        "valid",
    }
    assert blob["checkpoint"] == "snap-1"
    assert blob["factual"] == factual.to_json()
    assert blob["intervention"] == intervention.to_json()
    assert blob["valid"] is True


def test_a_pairing_from_another_checkpoint_is_not_valid() -> None:
    """**同一个请求、不同的起点**：配对不成立，但照样导出——它是一条该被记下的事实。"""
    factual, intervention = _pair()
    other_call = _call(
        checkpoint="snap-2", messages=factual.request.messages
    )
    moved = ModelExchange(
        request=other_call,
        reply=intervention.reply,
        replayed=True,
        at=AT + 1,
    )
    pairing = Pairing.from_records(factual, moved)
    assert pairing.same_checkpoint is False
    assert pairing.same_request is True
    assert pairing.valid is False
    # 列表照样被导出来：不可用不等于不存在。
    assert json.loads(export_pairings([pairing]))[0]["valid"] is False


def test_a_pairing_where_the_replay_resampled_is_not_valid() -> None:
    """**干预臂重新采了样**（交回的不是同一份字节）：`replay_reused` 为假。

    这一条正是 Assumption A.2 的第二个条件在模型侧的落点。
    """
    factual, intervention = _pair("答")
    resampled = ModelExchange(
        request=intervention.request,
        reply=ModelReply(text="另一次采样", raw=intervention.reply.raw),
        replayed=True,
        at=AT + 2,
    )
    pairing = Pairing.from_records(factual, resampled)
    assert pairing.same_checkpoint and pairing.same_request
    assert pairing.replay_reused is False
    assert pairing.valid is False


def test_an_intervention_that_was_not_replayed_is_not_valid() -> None:
    """干预臂若不是回放来的（`replayed=False`），它可能掺了新的随机性。"""
    factual, _ = _pair()
    fresh = ModelExchange(request=factual.request, reply=factual.reply, replayed=False)
    assert Pairing.from_records(factual, fresh).replay_reused is False


def test_pairings_match_by_replay_key_and_drop_orphans() -> None:
    """按**回放键**配对：只在一边出现的调用不配；顺序跟着 factual 走。"""
    first, first_play = _pair("一")
    second, second_play = _pair("二")
    orphan = ModelExchange(
        request=_call(checkpoint="snap-9"), reply=ModelReply(text="孤儿"), replayed=True
    )
    found = pairings([first, second], [second_play, first_play, orphan])
    assert len(found) == 2
    assert [item.factual.reply.text for item in found] == ["一", "二"]
    assert [item.intervention.reply.text for item in found] == ["一", "二"]
    # **孤儿的 checkpoint 不会被配进任何一对**。
    assert all(item.checkpoint == "snap-1" for item in found)


def test_export_pairings_is_deterministic_bytes() -> None:
    """同一份输入导出的字节**逐字节相同**——否则它没法被内容寻址地存下来。"""
    factual, intervention = _pair()
    one = export_pairings([Pairing.from_records(factual, intervention)])
    two = export_pairings([Pairing.from_records(factual, intervention)])
    assert one == two
    assert json.loads(one)[0]["checkpoint"] == "snap-1"


def test_a_v1_record_still_reads_and_keeps_its_checkpoint() -> None:
    """**旧记录不能因为改名就变成"没录过"**：v1 的 `snapshot` 回填成 checkpoint。"""
    _, exchange = _record()
    row = exchange.to_json()
    row.pop("checkpoint")
    row.pop("request_fingerprint")
    row["request"].pop("checkpoint")
    row["request"]["snapshot"] = "snap-1"
    row["contract"] = 1
    back = ModelExchange.from_json(row)
    assert back.checkpoint == "snap-1"
    assert back.request.messages == exchange.request.messages
    # 读回来之后，回放键与 v1 时的方向一致：同一个 checkpoint、同一个问题的键相同。
    assert back.request.fingerprint == exchange.request.fingerprint


def test_from_json_rejects_a_tampered_checkpoint() -> None:
    """顶层 checkpoint 与 request 里的对不上 → 拒绝（记录被改过）。"""
    _, exchange = _record()
    row = exchange.to_json()
    row["checkpoint"] = "another-snap"
    with pytest.raises(ValueError, match="checkpoint 对不上"):
        ModelExchange.from_json(row)


# ---------------------------------------------------------------- 小工具

def _never_called(_context: object) -> object:  # pragma: no cover — 它会抛
    raise AssertionError("model-replay 不许退回原实现：那等于发一次真实调用。")


def _context(root: Path | None, *, command: str, checkpoint: str = "snap-1"):
    from reassay.kernel.session import HandlerContext, Request
    from reassay.kernel.trace import TraceContext

    class FakeWorkspace:
        def __init__(self) -> None:
            if root is not None:
                self.state_dir = root

    return HandlerContext(
        workspace=FakeWorkspace(),  # type: ignore[arg-type]
        request=Request(
            source=Source.MODEL,
            subject=WHOM,
            capability="model",
            target=command,
            command=command,
        ),
        capability=None,  # type: ignore[arg-type]
        base_snapshot=checkpoint,
        trace=TraceContext.new(),
    )


def _dump_facts(path: Path, facts: FactLog) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(
        "\n".join(json.dumps(fact.to_json(), ensure_ascii=False) for fact in facts.entries())
        + "\n",
        encoding="utf-8",
    )


def _write_facts(root: Path, fact: object) -> Path:
    path = root / "facts.jsonl"
    path.write_text(
        json.dumps(fact.to_json(), ensure_ascii=False) + "\n",  # type: ignore[attr-defined]
        encoding="utf-8",
    )
    return path


def _write_rows(lines: object) -> Path:
    import tempfile

    directory = Path(tempfile.mkdtemp())
    path = directory / "facts.jsonl"
    path.write_text(
        "\n".join(json.dumps(line, ensure_ascii=False) for line in lines) + "\n",  # type: ignore[attr-defined]
        encoding="utf-8",
    )
    return path


def _write_raw(text: str) -> Path:
    import tempfile

    path = Path(tempfile.mkdtemp()) / "facts.jsonl"
    path.write_text(text, encoding="utf-8")
    return path
