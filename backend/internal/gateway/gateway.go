// Package gateway owns the loopback JSON-RPC 2.0 surface: the bespoke UI plane
// (std http.Server + Host/Origin hardening + per-boot admin token) and the
// dispatch table the future MCP agent plane will share.
//
// # Why bespoke, and where MCP plugs in
//
// docs/research/protocol_authority.md item 9 pins the decision: the MCP Go SDK
// is deferred (it is an external dependency and go.mod is frozen), but the
// dispatch table here is shaped so that
// `mcp.AddReceivingCustomMethod(server, method, handler)` can be wired later
// without touching any backend code. Concretely:
//
//   - Router.Handler exposes one entry point per method,
//     `func(context.Context, json.RawMessage) (any, error)`, which is exactly the
//     P/R shape AddReceivingCustomMethod wants.
//   - The table is data (manifest.Tools -> Router.methods), not control flow, so
//     an MCP adapter enumerates it: `for name := range r.Methods()`.
//   - Nothing in the handler path depends on HTTP: auth is resolved into a
//     context value before dispatch, so a stdio transport can inject the same
//     Principal and reuse Router.
//   - No MCP type appears in this package. The seam is
//     `Router.Methods()` + `Router.Handler()`, documented in README.md.
//
// # Planes
//
// Two credential planes share one table (frontend.md §2):
//
//	human plane — per-boot admin token (crypto/rand, 32 bytes, hex). Serves the
//	              Web UI, meta.*, approval.*, and every read.
//	agent plane — the caller's principal_token, passed through untouched. Serves
//	              only the methods whose contract signature carries it.
//
// Routing is derived from the manifest (§1 x-plane), so the plane table cannot
// drift from the contract; a cross-plane call is rejected before the backend is
// ever reached.
package gateway
