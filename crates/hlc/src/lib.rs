//! Hybrid logical clock.
//!
//! The clock gives every recorded event a unique, monotonic order. It never
//! resolves a conflict and never authorizes a write.

use std::fmt;
use std::time::{SystemTime, UNIX_EPOCH};

/// One hybrid logical timestamp.
#[derive(Debug, Clone, Copy, PartialEq, Eq, PartialOrd, Ord, Hash)]
pub struct Hlc {
    pub wall_ms: u64,
    pub counter: u32,
}

impl fmt::Display for Hlc {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(f, "{}.{}", self.wall_ms, self.counter)
    }
}

/// Wall-clock milliseconds since the Unix epoch.
#[expect(
    clippy::disallowed_methods,
    reason = "clock boundary: this function is the single production wall-clock read"
)]
pub fn wall_ms() -> u64 {
    match SystemTime::now().duration_since(UNIX_EPOCH) {
        Ok(d) => u64::try_from(d.as_millis()).unwrap_or(u64::MAX),
        Err(_) => 0,
    }
}

impl Hlc {
    /// First timestamp for a process that starts at `wall_ms`.
    pub fn starting_at(wall_ms: u64) -> Self {
        Hlc {
            wall_ms,
            counter: 0,
        }
    }

    /// Next timestamp. Strictly greater than the previous one, even if the
    /// wall clock stands still or moves backwards.
    pub fn tick(&mut self, now_ms: u64) -> Hlc {
        if now_ms > self.wall_ms {
            self.wall_ms = now_ms;
            self.counter = 0;
        } else {
            self.counter = self.counter.saturating_add(1);
        }
        *self
    }

    /// Next timestamp after observing a remote timestamp.
    pub fn observe(&mut self, remote: Hlc, now_ms: u64) -> Hlc {
        let wall = now_ms.max(self.wall_ms).max(remote.wall_ms);
        let counter = if wall == self.wall_ms && wall == remote.wall_ms {
            self.counter.max(remote.counter) + 1
        } else if wall == self.wall_ms {
            self.counter + 1
        } else if wall == remote.wall_ms {
            remote.counter + 1
        } else {
            0
        };
        self.wall_ms = wall;
        self.counter = counter;
        *self
    }

    /// A comparable key for storage and cursors.
    pub fn key(&self) -> (u64, u32) {
        (self.wall_ms, self.counter)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn tick_is_strictly_increasing_with_a_frozen_clock() {
        let mut clock = Hlc::starting_at(1_000);
        let mut previous = clock;
        for _ in 0..100_000 {
            let next = clock.tick(1_000);
            assert!(next > previous);
            previous = next;
        }
    }

    #[test]
    fn tick_survives_a_backwards_clock() {
        let mut clock = Hlc::starting_at(5_000);
        let first = clock.tick(5_000);
        let second = clock.tick(1_000);
        assert!(second > first, "a backwards clock must not reorder events");
        assert_eq!(second.wall_ms, 5_000);
        assert_eq!(second.counter, 2);
    }

    #[test]
    fn tick_advances_wall_and_resets_counter() {
        let mut clock = Hlc::starting_at(1_000);
        let _ = clock.tick(1_000);
        let next = clock.tick(2_000);
        assert_eq!(
            next,
            Hlc {
                wall_ms: 2_000,
                counter: 0
            }
        );
    }

    #[test]
    fn observe_keeps_monotonicity_across_remotes() {
        let mut clock = Hlc::starting_at(1_000);
        let remote = Hlc {
            wall_ms: 3_000,
            counter: 7,
        };
        let next = clock.observe(remote, 1_000);
        assert!(next > remote);
        assert!(next > Hlc::starting_at(1_000));
        assert_eq!(
            next,
            Hlc {
                wall_ms: 3_000,
                counter: 8
            }
        );
    }

    #[test]
    fn observe_picks_counter_plus_one_on_equal_walls() {
        let mut clock = Hlc {
            wall_ms: 100,
            counter: 2,
        };
        let next = clock.observe(
            Hlc {
                wall_ms: 100,
                counter: 9,
            },
            100,
        );
        assert_eq!(
            next,
            Hlc {
                wall_ms: 100,
                counter: 10
            }
        );
    }

    #[test]
    fn observe_local_wall_increments_self_counter() {
        let mut clock = Hlc {
            wall_ms: 100,
            counter: 1,
        };
        let next = clock.observe(
            Hlc {
                wall_ms: 90,
                counter: 5,
            },
            100,
        );
        assert_eq!(
            next,
            Hlc {
                wall_ms: 100,
                counter: 2
            }
        );
    }

    #[test]
    fn key_matches_fields() {
        let h = Hlc {
            wall_ms: 7,
            counter: 3,
        };
        assert_eq!(h.key(), (7, 3));
    }
}
