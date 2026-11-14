//! 模块交流：经 Bus 进 Kernel，不直连改受保护服务状态。

use crate::kernel::hlc::{HlcHub, HlcStamp};
use std::collections::VecDeque;

#[derive(Debug, Clone, Copy, PartialEq, Eq, PartialOrd, Ord)]
pub enum Endpoint {
    Kernel,
    /// Protected
    Fs,
    Sql,
    /// External
    Emitter,
    Listener,
    /// 流水线草稿端点（不占服务表）
    ContextCompiler,
    ModelServer,
    CommandCompiler,
}

impl Endpoint {
    pub fn as_str(self) -> &'static str {
        match self {
            Self::Kernel => "kernel",
            Self::Fs => "fs",
            Self::Sql => "sql",
            Self::Emitter => "emitter",
            Self::Listener => "listener",
            Self::ContextCompiler => "context_compiler",
            Self::ModelServer => "model_server",
            Self::CommandCompiler => "command_compiler",
        }
    }
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Envelope {
    pub from: Endpoint,
    pub to: Endpoint,
    pub topic: String,
    pub body: String,
    pub hlc: HlcStamp,
}

#[derive(Debug, Default)]
pub struct Bus {
    queue: VecDeque<Envelope>,
}

impl Bus {
    pub fn new() -> Self {
        Self::default()
    }

    pub fn send(
        &mut self,
        hlc: &mut HlcHub,
        from: Endpoint,
        to: Endpoint,
        topic: impl Into<String>,
        body: impl Into<String>,
    ) -> Envelope {
        let stamp = hlc.tick();
        let env = Envelope {
            from,
            to,
            topic: topic.into(),
            body: body.into(),
            hlc: stamp,
        };
        self.queue.push_back(env.clone());
        env
    }

    pub fn send_with_remote(
        &mut self,
        hlc: &mut HlcHub,
        remote: &HlcStamp,
        from: Endpoint,
        to: Endpoint,
        topic: impl Into<String>,
        body: impl Into<String>,
    ) -> Envelope {
        let stamp = hlc.receive(remote);
        let env = Envelope {
            from,
            to,
            topic: topic.into(),
            body: body.into(),
            hlc: stamp,
        };
        self.queue.push_back(env.clone());
        env
    }

    pub fn poll(&mut self) -> Option<Envelope> {
        self.queue.pop_front()
    }

    pub fn len(&self) -> usize {
        self.queue.len()
    }

    pub fn is_empty(&self) -> bool {
        self.queue.is_empty()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn green_bus_emitter_to_kernel() {
        let mut hub = HlcHub::new("k0");
        let mut bus = Bus::new();
        bus.send(
            &mut hub,
            Endpoint::Emitter,
            Endpoint::Kernel,
            "event",
            "model/reply",
        );
        let a = bus.poll().unwrap();
        assert_eq!(a.from, Endpoint::Emitter);
        assert_eq!(a.to, Endpoint::Kernel);
    }

    /// 端点名字是线上契约（Kernel log 里就写这些词）。
    #[test]
    fn green_every_endpoint_has_its_own_name() {
        let expected = [
            (Endpoint::Kernel, "kernel"),
            (Endpoint::Fs, "fs"),
            (Endpoint::Sql, "sql"),
            (Endpoint::Emitter, "emitter"),
            (Endpoint::Listener, "listener"),
            (Endpoint::ContextCompiler, "context_compiler"),
            (Endpoint::ModelServer, "model_server"),
            (Endpoint::CommandCompiler, "command_compiler"),
        ];
        for (endpoint, name) in expected {
            assert_eq!(endpoint.as_str(), name);
        }
    }

    #[test]
    fn green_send_carries_the_whole_envelope() {
        let mut hub = HlcHub::new("k0");
        let mut bus = Bus::new();
        assert!(bus.is_empty());
        let sent = bus.send(
            &mut hub,
            Endpoint::Fs,
            Endpoint::Kernel,
            "topic-x",
            "body-y",
        );
        assert_eq!(sent.from, Endpoint::Fs);
        assert_eq!(sent.to, Endpoint::Kernel);
        assert_eq!(sent.topic, "topic-x");
        assert_eq!(sent.body, "body-y");
        assert_eq!(sent.hlc.node, "k0");
        assert_eq!(bus.len(), 1);
        assert!(!bus.is_empty());
        let polled = bus.poll().expect("one envelope is queued");
        assert_eq!(polled, sent);
        assert_eq!(bus.len(), 0);
        assert!(bus.is_empty());
        assert!(bus.poll().is_none(), "queue is drained");
    }

    /// 带远端戳的发送：HLC 要合并远端，而不是本地自增了事。
    #[test]
    fn green_send_with_remote_merges_the_stamp() {
        let mut hub = HlcHub::new("k0");
        let mut bus = Bus::new();
        let remote = HlcStamp {
            physical_ms: u64::MAX / 2,
            logical: 4,
            node: "svc".into(),
        };
        let sent = bus.send_with_remote(
            &mut hub,
            &remote,
            Endpoint::Emitter,
            Endpoint::Kernel,
            "t",
            "b",
        );
        assert_eq!(sent.hlc.physical_ms, u64::MAX / 2, "remote stamp wins");
        assert_eq!(sent.hlc.logical, 5);
        assert_eq!(sent.hlc.node, "k0", "node stays local");
        assert_eq!(hub.peek().physical_ms, u64::MAX / 2);
    }
}
