# Configuration Permission Lock and Extension Rules

[Back to Platform Architecture](../ARCHITECTURE.md) | [Stable Contracts](../CONTRACTS.md)

Configuration is a versioned, digest-addressed composition of provider/model selection, static Persona prefix, Skills, allowed Tools, and execution budgets.

- Every run locks an immutable Configuration revision and SHA-256 digest.
- Capabilities can only be attenuated when delegating to a skill or child session; no component can widen permissions beyond its parent Configuration lock.
- Secrets and BYOK credentials resolve only inside `modelserver` and are never copied into session events, tool contexts, or telemetry payloads.

The locked prefix supports [Session prefix KV cache affinity](SESSION.md), while the locked capability scope constrains the [Code Mode compiler](CODE_MODE.md) running in `projectserver`.
