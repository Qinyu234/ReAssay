# Configuration Permission Lock and Extension Rules

[Back to Platform Architecture](../ARCHITECTURE.md) |
[Stable Contracts](../CONTRACTS.md)

Configuration is a versioned, digest-addressed composition of provider/model
selection, static Persona prefix, Skills, allowed Tools, and execution budgets.

- Every run locks an immutable Configuration revision and SHA-256 digest.
- Capabilities can only be attenuated when delegating to a skill or child session.
- Secrets and BYOK credentials resolve only inside `modelserver` and never enter
  Session events, tool contexts, or telemetry payloads.

The locked prefix supports [Session prefix KV cache affinity](SESSION.md), while
the locked capability scope constrains the [Code Mode compiler](CODE_MODE.md) in
the project runtime.

## Current Checkout

Configuration storage, revision digests, model binding, and tool filtering exist
as libraries. End-to-end capability preflight and attenuation are not yet proven.
The hardened endpoint policy supports loopback-by-default access and operator
allowlisting, but `go/cmd/modelserver` does not expose those settings yet.
