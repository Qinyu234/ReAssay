# trace — Working Draft

`trace` is append-only linkage and execution evidence. It answers which context, instruction, workspace boundary, actor, and experiment run an event belongs to. It is not a workflow controller or a replacement for source records.

Link stable identifiers rather than copying payloads:

- `context` messages, model calls, tool definitions, and results;
- source instruction spans, compiled `execution_history` records, and HLC boundaries;
- `workspace` roots, snapshots, and relevant ignore state;
- actor and permission decisions from `authority`;
- experiment, case, attempt, subagent, and job identifiers.

Append corrections as new events. HLC orders actual events; dependency links describe relationships. `execution_history` is the source for filesystem reconstruction. OpenTelemetry may provide export names and structure, but sampled or redacted telemetry is not the canonical replay record.

Retention, privacy, event granularity, and payload references remain open.
