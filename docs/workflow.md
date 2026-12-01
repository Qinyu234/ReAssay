# workflow — Working Draft

`workflow` is the control surface for resumable, multi-step work that cannot be expressed as one compiled instruction sequence or a normal context/tool cycle. Its API and grammar are not designed yet.

Do not duplicate simple Bash composition, message history, or execution records. A workflow may coordinate delegation, waiting, cancellation, and resumption, but each step still passes through `authority`; `trace` records what happened.

The API direction should accommodate multiagent + multiuser use. Current operation remains singleplayer + multiagent. Permissions across delegation, pause, and resume are the main unresolved constraint: composition must not widen a grant, and resumed work must recheck it.

Task dispatch at blocked points is future work. Do not infer a workflow DSL, graph editor, retry policy, or scheduler from this draft.
