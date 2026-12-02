---
name: mythical-man-month
description: "Apply core software engineering principles from The Mythical Man-Month through an AI-coding-era lens to evaluate architecture, scope, schedules, and team workflows. Use for architecture reviews, estimation checks, team/AI planning, or when discussing Brooks's Law, No Silver Bullet, or the Second-System Effect."
disable-model-invocation: true
---

# The Mythical Man-Month (AI-Era Engineering Principles)

## Core Principles

1. **Men and months are not interchangeable**: 10 people × 1 month ≠ 1 person × 10 months.
2. **Adding people to a late project makes it later**: Engineers think differently; 10 people each directing AI still lose to 1 person going deep, and one person's attention caps how much AI can accelerate them.
3. **Conceptual integrity comes first**: Architecture must be guarded by a few core designers, avoiding "design by committee" compromises.
4. **Small surgical teams**: Organize around 1 lead surgeon + support roles; split large projects into parallel small teams.
5. **Beware the Second-System Effect**: After a cautious v1, v2 easily over-engineers and piles on features until complexity and cost spiral out of control.
6. **Communication & onboarding tax**: Larger teams incur steep coordination overhead; onboarding newcomers directly drains senior capacity.
7. **No Silver Bullet**: Tools and AI improve *implementation (accidental complexity)*, while the fundamental difficulty is *deciding what to build (essential complexity / conceptual design)*—no single technology delivers an order-of-magnitude speedup.
8. **Written specifications are the core medium**: Verbal alignment is unreliable; lock decisions and design intent into written specs—now also considering stricter formal languages and verification.
9. **Optimistic estimation & time-allocation trap**: Historically 1/3 planning, 1/6 coding, 1/4 component test, 1/4 system test (testing takes 3× coding); as coding time shrinks, planning and testing take an even larger share.
10. **Four complexity tiers**: Program < Programming Product < Programming System < Systems Product.

## Review Checkpoints

When reviewing architecture, scope, schedules, or AI collaboration plans, give direct judgments against these checks:

- **Architecture & design review**: Confirm conceptual integrity is owned by a few people, block Second-System over-engineering, and require written specs to lock core decisions and design intent.
- **Scope & delivery tier**: Clarify essential complexity (what to build) and state which of the four tiers is targeted, preventing AI-built prototypes from being mistaken for production Systems Products.
- **Schedule & estimate audit**: Check schedules against a **2/5 planning · negligible coding · 3/5 testing** ratio; call out the blind spot that faster AI coding shrinks total delivery time proportionally.
- **Team & AI workflow planning**: Prefer parallel small "lead + AI/support" teams; push back on adding people or blindly stacking AI onto late work, and explicitly account for communication and newcomer/agent overhead.
