//! HLC 中枢（Hybrid Logical Clock）：Kernel 入流与 Bus 消息的排序戳。

use std::time::{SystemTime, UNIX_EPOCH};

/// 混合逻辑钟：物理毫秒 + 逻辑计数 + 节点。
#[derive(Debug, Clone, PartialEq, Eq, PartialOrd, Ord)]
pub struct HlcStamp {
    pub physical_ms: u64,
    pub logical: u64,
    pub node: String,
}

impl HlcStamp {
    pub fn wire(&self) -> String {
        format!("hlc={}.{}.{}", self.physical_ms, self.logical, self.node)
    }
}

#[derive(Debug, Clone)]
pub struct HlcHub {
    node: String,
    last: HlcStamp,
}

impl HlcHub {
    pub fn new(node: impl Into<String>) -> Self {
        let node = node.into();
        Self {
            last: HlcStamp {
                physical_ms: 0,
                logical: 0,
                node: node.clone(),
            },
            node,
        }
    }

    pub fn node(&self) -> &str {
        &self.node
    }

    pub fn peek(&self) -> &HlcStamp {
        &self.last
    }

    /// 本地事件：推进 HLC。
    pub fn tick(&mut self) -> HlcStamp {
        let now = wall_ms();
        if now > self.last.physical_ms {
            self.last.physical_ms = now;
            self.last.logical = 0;
        } else {
            self.last.logical = self.last.logical.saturating_add(1);
        }
        self.last.node = self.node.clone();
        self.last.clone()
    }

    /// 收到外来戳后合并再前进（微服务/模块消息入 Kernel）。
    pub fn receive(&mut self, remote: &HlcStamp) -> HlcStamp {
        let now = wall_ms();
        let max_phys = now.max(self.last.physical_ms).max(remote.physical_ms);
        if max_phys == self.last.physical_ms && max_phys == remote.physical_ms {
            self.last.logical = self.last.logical.max(remote.logical).saturating_add(1);
            self.last.physical_ms = max_phys;
        } else if max_phys == self.last.physical_ms {
            self.last.logical = self.last.logical.saturating_add(1);
        } else if max_phys == remote.physical_ms {
            self.last.physical_ms = remote.physical_ms;
            self.last.logical = remote.logical.saturating_add(1);
        } else {
            self.last.physical_ms = now;
            self.last.logical = 0;
        }
        self.last.node = self.node.clone();
        self.last.clone()
    }
}

fn wall_ms() -> u64 {
    SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .map(|d| d.as_millis() as u64)
        .unwrap_or(0)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn green_ticks_monotonic() {
        let mut hub = HlcHub::new("k0");
        let a = hub.tick();
        let b = hub.tick();
        assert!(b >= a);
    }

    #[test]
    fn green_receive_merges_remote() {
        let mut hub = HlcHub::new("k0");
        let _ = hub.tick();
        let remote = HlcStamp {
            physical_ms: hub.peek().physical_ms.saturating_add(10_000),
            logical: 3,
            node: "svc-b".into(),
        };
        let after = hub.receive(&remote);
        assert!(after.physical_ms >= remote.physical_ms);
        assert_eq!(after.node, "k0");
    }

    /// 线上形状是契约：`hlc=物理.逻辑.节点`。
    #[test]
    fn green_wire_is_the_documented_shape() {
        let stamp = HlcStamp {
            physical_ms: 1_700_000_000_123,
            logical: 7,
            node: "k0".into(),
        };
        assert_eq!(stamp.wire(), "hlc=1700000000123.7.k0");
    }

    #[test]
    fn green_node_and_peek_start_at_genesis() {
        let hub = HlcHub::new("node-a");
        assert_eq!(hub.node(), "node-a");
        let peeked = hub.peek();
        assert_eq!(peeked.physical_ms, 0);
        assert_eq!(peeked.logical, 0);
        assert_eq!(peeked.node, "node-a");
    }

    /// 本地钟走到「比墙钟还新」时，tick 只推逻辑位、不动物理位。
    #[test]
    fn green_tick_keeps_a_future_physical_and_bumps_logical() {
        let mut hub = HlcHub::new("k0");
        hub.last = HlcStamp {
            physical_ms: u64::MAX / 2,
            logical: 5,
            node: "k0".into(),
        };
        let stamp = hub.tick();
        assert_eq!(stamp.physical_ms, u64::MAX / 2, "future stamp must stand");
        assert_eq!(stamp.logical, 6);
        assert_eq!(stamp.node, "k0");
    }

    /// 同一毫秒内连续 tick：逻辑位 +1，物理位不变（`>` 不能写成 `>=`）。
    #[test]
    fn green_tick_in_the_same_millisecond_bumps_logical() {
        let mut hub = HlcHub::new("k0");
        let mut observed = None;
        for _ in 0..50 {
            hub.last = HlcStamp {
                physical_ms: wall_ms(),
                logical: 41,
                node: "k0".into(),
            };
            let stamp = hub.tick();
            if stamp.logical == 42 {
                observed = Some(stamp);
                break;
            }
        }
        let stamp = observed.expect("50 tries must land inside one millisecond");
        assert_eq!(stamp.logical, 42, "same-ms tick increments the logical bit");
    }

    /// receive 四种弯：两边同刻、只有本地新、只有远端新、墙钟最新。
    #[test]
    fn green_receive_covers_every_branch() {
        // 1) 本地与远端同一物理刻：逻辑取两者较大 + 1。
        let mut hub = HlcHub::new("k0");
        hub.last = HlcStamp {
            physical_ms: u64::MAX / 2,
            logical: 2,
            node: "k0".into(),
        };
        let remote = HlcStamp {
            physical_ms: u64::MAX / 2,
            logical: 9,
            node: "svc".into(),
        };
        let stamp = hub.receive(&remote);
        assert_eq!(stamp.physical_ms, u64::MAX / 2);
        assert_eq!(stamp.logical, 10);

        // 2) 只有本地新：逻辑 + 1。
        let mut hub = HlcHub::new("k0");
        hub.last = HlcStamp {
            physical_ms: u64::MAX / 2,
            logical: 2,
            node: "k0".into(),
        };
        let remote = HlcStamp {
            physical_ms: 1,
            logical: 99,
            node: "svc".into(),
        };
        let stamp = hub.receive(&remote);
        assert_eq!(stamp.physical_ms, u64::MAX / 2);
        assert_eq!(stamp.logical, 3, "a stale remote must not jump the clock");

        // 3) 只有远端新：跟到远端的物理刻，逻辑 = 远端 + 1。
        let mut hub = HlcHub::new("k0");
        hub.last = HlcStamp {
            physical_ms: 1,
            logical: 2,
            node: "k0".into(),
        };
        let remote = HlcStamp {
            physical_ms: u64::MAX / 2,
            logical: 40,
            node: "svc".into(),
        };
        let stamp = hub.receive(&remote);
        assert_eq!(stamp.physical_ms, u64::MAX / 2);
        assert_eq!(stamp.logical, 41);

        // 4) 墙钟最新：物理刻取 now，逻辑归零。
        let mut hub = HlcHub::new("k0");
        hub.last = HlcStamp {
            physical_ms: 1,
            logical: 2,
            node: "k0".into(),
        };
        let remote = HlcStamp {
            physical_ms: 2,
            logical: 40,
            node: "svc".into(),
        };
        let stamp = hub.receive(&remote);
        assert!(stamp.physical_ms > 1_600_000_000_000, "wall clock wins");
        assert_eq!(stamp.logical, 0);
    }
}
