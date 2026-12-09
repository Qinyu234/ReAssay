//! JSON-RPC 2.0 over loopback HTTP.
//!
//! The UI is a projection client: it sends instruction names and receives values
//! or a typed error. Every accepted instruction records exactly one trace.

mod handlers;
mod params;
mod state;
mod wire;
mod write;

#[cfg(test)]
mod tests;

pub use handlers::dispatch;
pub use state::{AppState, RpcError, Session};
pub use wire::{envelope, handle_body, serve, MAX_BODY_BYTES};
