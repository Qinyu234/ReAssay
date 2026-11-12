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
    /// 流水线草稿端点（可不在 Registry Zone 表）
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
}
