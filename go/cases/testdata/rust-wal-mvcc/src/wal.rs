mod codec;
mod cursor;
mod record;

pub use codec::{decode, encode};
pub use record::{Record, WalError};
