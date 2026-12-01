# authority — Working Draft

`authority` decides which human, agent, subagent, or service may perform an operation and within which scope.

Permissions are checked against compiled effects, not only source text. A grant may constrain operation type, workspace/path, tools, network, secrets, and delegation. A composed instruction or child agent cannot gain more authority than its caller. Recheck permission at execution and after resumption.

`filesystem` defines file effects; `workflow` may compose and delegate them; `concurrency` does not grant access; `trace` records decisions. `.gitignore` controls default discovery scope, not permission. Reversible `remove` retains data for reconstruction; physical purge and external side effects are separate authority classes.

Approval granularity, grant storage, revocation, secret isolation, and multiuser grant/ownership semantics remain open. The API direction is multiagent + multiuser; current operation is singleplayer + multiagent.
