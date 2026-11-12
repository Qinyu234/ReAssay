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
}
