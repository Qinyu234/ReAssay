"""工作契约：Goal/Eval 是数据，H4 钉住评价标准。"""

from __future__ import annotations

import pytest

from reassay.kernel.contracts import (
    ConfigStatus,
    ContractError,
    Eval,
    EvalCriterion,
    EvaluationContract,
    EvaluationUndecided,
    Goal,
    GoalEvalMap,
    IntentConfig,
    ObjectiveRewrite,
    OptimizationRun,
    Policy,
)


def _goal() -> Goal:
    return Goal(statement="把文档改对", source="user: 2026-10-27")


def _criterion(cid: str = "c1", *, scored: bool = True) -> EvalCriterion:
    return EvalCriterion(
        criterion_id=cid,
        statement="链接都能打开",
        evidence_kind="link_check" if scored else None,
        scored=scored,
    )


def test_goal_requires_statement_and_source() -> None:
    with pytest.raises(ValueError):
        Goal(statement="", source="s")
    with pytest.raises(ValueError):
        Goal(statement="x", source="")


def test_scored_criterion_requires_evidence_kind() -> None:
    with pytest.raises(ValueError):
        EvalCriterion("c1", "对", evidence_kind=None, scored=True)


def test_unscored_criterion_is_explicit() -> None:
    criterion = _criterion(scored=False)
    evaluation = Eval((criterion,))
    assert evaluation.unscored == (criterion,)


def test_duplicate_criterion_id_is_rejected() -> None:
    with pytest.raises(ValueError):
        Eval((_criterion("c1"), _criterion("c1")))


def test_uncovered_criteria_are_visible() -> None:
    goal = _goal()
    evaluation = Eval((_criterion("c1"), _criterion("c2")))
    mapping = GoalEvalMap(goal=goal, eval=evaluation, links=(("c1", "clause-1"),))
    assert [item.criterion_id for item in mapping.uncovered] == ["c2"]
    with pytest.raises(ContractError):
        mapping.require_covered()


def test_full_coverage_passes() -> None:
    goal = _goal()
    evaluation = Eval((_criterion("c1"),))
    mapping = GoalEvalMap(goal=goal, eval=evaluation, links=(("c1", "clause-1"),))
    assert mapping.uncovered == ()
    mapping.require_covered()


def test_link_to_unknown_criterion_is_rejected() -> None:
    with pytest.raises(ValueError):
        GoalEvalMap(
            goal=_goal(),
            eval=Eval((_criterion("c1"),)),
            links=(("nope", "clause"),),
        )


def test_intent_config_confirmation_is_recorded() -> None:
    config = IntentConfig(
        goal=_goal(), eval=Eval((_criterion(),)), sources=("raw.txt",)
    )
    assert config.status is ConfigStatus.DRAFT
    confirmed = config.confirm(by="alice", at=1.0)
    assert confirmed.confirmed
    assert confirmed.confirmed_by == "alice"
    assert confirmed.confirmed_at == 1.0
    with pytest.raises(ContractError):
        confirmed.confirm(by="bob", at=2.0)


def test_confirmation_is_not_authorization() -> None:
    config = IntentConfig(goal=_goal(), eval=Eval((_criterion(),)))
    confirmed = config.confirm(by="alice", at=1.0)
    for forbidden in ("authorize", "grant", "permission", "allow"):
        assert not hasattr(confirmed, forbidden)


def test_policy_is_versioned_data() -> None:
    policy = Policy(name="conservative", version=1, params=(("thinking", "low"),))
    assert policy.params == (("thinking", "low"),)
    with pytest.raises(ValueError):
        Policy(name="", version=1)


def test_evaluation_pin_changes_when_criteria_change() -> None:
    first = EvaluationContract(goal=_goal(), eval=Eval((_criterion("c1"),)))
    second = EvaluationContract(goal=_goal(), eval=Eval((_criterion("c2"),)))
    assert first.pin != second.pin


def test_optimization_cannot_rewrite_its_objective() -> None:
    contract = EvaluationContract(goal=_goal(), eval=Eval((_criterion("c1"),)))
    run = OptimizationRun(
        contract=contract, policy=Policy(name="p", version=1)
    )
    run.assert_contract(contract)
    changed = EvaluationContract(
        goal=_goal(), eval=Eval((_criterion("c1", scored=False),))
    )
    with pytest.raises(ObjectiveRewrite):
        run.assert_contract(changed)


def test_scoring_is_unresolved_not_zero() -> None:
    with pytest.raises(EvaluationUndecided):
        OptimizationRun.score(criterion=_criterion(), value=0.0)
