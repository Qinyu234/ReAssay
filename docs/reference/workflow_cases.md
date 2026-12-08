# Workflow case studies

Illustrative, not executable. Vendor snippets are compressed to the structural minimum; they show how the system expresses a workflow, not a supported API surface. ReAssay snippets use the current spec syntax as a design example.

Shared initialization:

```text
agent_spec = preset × model_spec × auth_seed
```

`agent_spec` is immutable and versioned. A workflow agent step references one version; a session pins one version at creation.

## 1. LangGraph: agent loop, checkpoint, interrupt

Typical shape: `StateGraph`, conditional edge, checkpointer, `interrupt()`.

Native sketch:

```python
class State(TypedDict):
    question: str
    docs: list[str]
    draft: str
    verdict: str

def approve(state):
    decision = interrupt({"draft": state["draft"]})
    return {"approved": decision}

g = StateGraph(State)
g.add_node("retrieve", retrieve)
g.add_node("draft", draft)
g.add_node("critique", critique)
g.add_node("revise", revise)
g.add_node("approve", approve)

g.add_edge(START, "retrieve")
g.add_edge("retrieve", "draft")
g.add_edge("draft", "critique")
g.add_conditional_edges(
    "critique",
    lambda s: "revise" if s["verdict"] != "pass" else "approve",
)
g.add_edge("revise", "critique")
g.add_edge("approve", END)

app = g.compile(checkpointer=InMemorySaver())
```

ReAssay:

```text
agent_spec writer_v2 {
  preset     = writer
  model_spec = { provider: "openai", model: "...", think_effort: "high" }
  auth_seed  = { read: ["workspace/**"], write: [], exec: ["search_index@2"] }
}

agent_spec critic_v1 {
  preset     = critic
  model_spec = { provider: "openai", model: "...", think_effort: "high" }
  auth_seed  = { read: ["workspace/**"], write: [], exec: [] }
}

workflow research_loop {
  input question

  step retrieve = tool(search_index@2) { in = question, out = docs }
  step draft    = agent(writer_v2)     { in = docs, out = draft }
  step critique = agent(critic_v1)     { in = draft, out = verdict }
  step revise   = agent(writer_v2)     { in = draft + verdict, out = draft }
  step approve  = human_gate            { in = draft, out = approved }

  series {
    retrieve
    draft
    loop(
      body = series(critique, revise),
      while = critique.verdict != "pass",
      max_iterations = 3,
      budget = { tokens = 120000 }
    )
    approve
  }
}
```

| LangGraph | ReAssay |
|---|---|
| `add_node` / `add_edge` | `step` + `series` |
| conditional edge | `loop(while=...)` / `on_error` |
| `interrupt()` | `human_gate` |
| checkpointer | `(run_id, seq, trace_id)` |
| `thread_id` | `session` / `run_id` |
| inline model binding | `agent(agent_spec)` |

## 2. n8n: trigger, node graph, wait, fanout

Typical shape: webhook trigger, HTTP nodes, `Wait`, human review, Slack fanout.

Native sketch:

```json
{
  "nodes": [
    { "name": "Webhook", "type": "n8n-nodes-base.webhook" },
    { "name": "Fetch CRM", "type": "n8n-nodes-base.httpRequest" },
    { "name": "Enrich", "type": "n8n-nodes-base.httpRequest" },
    { "name": "Score", "type": "@n8n/n8n-nodes-langchain.agent" },
    { "name": "Wait", "type": "n8n-nodes-base.wait" },
    { "name": "Approve", "type": "n8n-nodes-base.humanInTheLoop" },
    { "name": "Notify Ops", "type": "n8n-nodes-base.slack" },
    { "name": "Notify Sales", "type": "n8n-nodes-base.slack" }
  ],
  "connections": {
    "Webhook":   { "main": [[{ "node": "Fetch CRM", "type": "main", "index": 0 }]] },
    "Fetch CRM": { "main": [[{ "node": "Enrich", "type": "main", "index": 0 }]] },
    "Enrich":    { "main": [[{ "node": "Score", "type": "main", "index": 0 }]] },
    "Score":     { "main": [[{ "node": "Wait", "type": "main", "index": 0 }]] },
    "Wait":      { "main": [[{ "node": "Approve", "type": "main", "index": 0 }]] },
    "Approve":   { "main": [[
      { "node": "Notify Ops", "type": "main", "index": 0 },
      { "node": "Notify Sales", "type": "main", "index": 0 }
    ]] }
  }
}
```

ReAssay:

```text
trigger webhook("/lead") {
  start = lead_intake
  input = request.body
}

agent_spec lead_scorer_v4 {
  preset     = lead_scorer
  model_spec = { provider: "openai", model: "...", think_effort: "medium" }
  auth_seed  = { read: ["workspace/**"], write: [], exec: ["crm.get@2", "company.enrich@1"] }
}

workflow lead_intake {
  input payload

  step fetch   = tool(crm.get@2)        { in = payload,  out = customer }
  step enrich  = tool(company.enrich@1) { in = customer, out = profile }
  step score   = agent(lead_scorer_v4)  { in = profile,  out = score }
  step wait    = wait(duration = "24h")
  step approve = human_gate

  step notify_ops   = tool(slack.post@1) { channel = "#ops" }
  step notify_sales = tool(slack.post@1) { channel = "#sales" }

  series(
    fetch, enrich, score, wait, approve,
    fanout(all, [notify_ops, notify_sales])
  )
}
```

| n8n | ReAssay |
|---|---|
| Webhook / Schedule trigger | `trigger` -> `workflow.start` |
| node connection | `step` + `series` / edge |
| `Wait` | `wait(duration=...)` |
| `Split In Batches` | bounded `loop` |
| `Merge` / multiple branches | `fanout(all, [...])` |
| error workflow | `on_error` policy |
| subworkflow | `step x = workflow(child)` |
| per-node retry | `step { retry = ... }` |

## 3. Temporal: order saga, retry, signal

Typical shape: durable workflow, activities, retry policy, signal, explicit compensation.

Native sketch:

```ts
import {
  proxyActivities,
  defineSignal,
  setHandler,
} from '@temporalio/workflow';

const { reserve, charge, ship, release, refund } = proxyActivities<Activities>({
  startToCloseTimeout: '30s',
  retry: {
    initialInterval: '1s',
    backoffCoefficient: 2,
    maximumAttempts: 5,
  },
});

export const cancelOrder = defineSignal('cancelOrder');

export async function orderSaga(order: Order) {
  let cancelled = false;
  setHandler(cancelOrder, () => { cancelled = true; });

  const reservation = await reserve(order);
  let payment;

  try {
    payment = await charge(order);
  } catch (err) {
    await release(reservation);
    throw err;
  }

  try {
    await ship(order);
  } catch (err) {
    await refund(payment);
    await release(reservation);
    throw err;
  }

  if (cancelled) {
    await release(reservation);
  }
}
```

ReAssay:

```text
signal cancel_order

workflow order_saga {
  input order

  step reserve = tool(inventory.reserve@3) {
    in = order
    out = reservation
    retry = { max_attempts: 5, backoff: "exponential" }
    timeout = "30s"
    idempotency_key = order.id
  }

  step charge = tool(payment.charge@2) {
    in = order
    out = payment
    retry = { max_attempts: 3, non_retryable: ["card_declined"] }
    idempotency_key = order.id
  }

  step ship = tool(shipping.create@1) { in = order, out = shipment }

  step release = tool(inventory.release@1) { in = reservation }
  step refund  = tool(payment.refund@1)    { in = payment }

  series(reserve, charge, ship)

  on_error(charge) = release
  on_error(ship)   = series(refund, release)
  on_signal(cancel_order) = cancel
}
```

| Temporal | ReAssay |
|---|---|
| workflow function | `workflow` spec |
| activity | registered `tool` step |
| event history | append-only run events |
| `RetryPolicy` | `retry` step policy |
| timer / sleep | `wait(duration=...)` |
| signal | `signal` / `on_signal` |
| child workflow | `step x = workflow(child)` |
| compensation | explicit `on_error` edge; no fake rollback |

## Shared layering

```text
graph spec
  + agent(agent_spec) step
  + registered tool step
  + series / bounded loop / fanout(all|race)
  + step policy: retry / timeout / on_error
  + run control: signal / cancel / fork
```

LangGraph contributes the agent loop and interrupt shape. n8n contributes triggers, waits, and visual dataflow. Temporal contributes durable activity semantics, recorded results, retries, and signals.
