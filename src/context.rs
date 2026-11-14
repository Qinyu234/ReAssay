use crate::message::{Block, Role};
use std::collections::BTreeMap;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum DialogueChoice {
    Reuse,
    Fresh,
}

/// 顺序有关 → Sequential；顺序无关 → Bundle。
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum OrderKind {
    Fixed,
    Free,
}

/// Compiler 回传的策略载体：context 文件（非旁路 transcript）。
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ContextFile {
    pub dialogue: String,
    pub seq: u64,
    pub role: Role,
    pub body: String,
}

impl ContextFile {
    pub fn from_block(block: &Block) -> Self {
        Self {
            dialogue: block.dialogue.clone(),
            seq: block.seq,
            role: block.role,
            body: block.body.clone(),
        }
    }

    pub fn path(&self) -> String {
        crate::message::block_path(&self.dialogue, self.seq, self.role)
    }

    pub fn to_block(&self) -> Block {
        Block {
            dialogue: self.dialogue.clone(),
            seq: self.seq,
            role: self.role,
            body: self.body.clone(),
        }
    }
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum ContextStrategy {
    /// 顺序固定：顺着传
    Sequential(Vec<ContextFile>),
    /// 顺序无关：按 path key 结构化抱起来
    Bundle(BTreeMap<String, ContextFile>),
}

impl ContextStrategy {
    pub fn order(&self) -> OrderKind {
        match self {
            Self::Sequential(_) => OrderKind::Fixed,
            Self::Bundle(_) => OrderKind::Free,
        }
    }

    pub fn from_blocks(blocks: &[Block], order: OrderKind) -> Self {
        match order {
            OrderKind::Fixed => {
                Self::Sequential(blocks.iter().map(ContextFile::from_block).collect())
            }
            OrderKind::Free => {
                let mut parts = BTreeMap::new();
                for block in blocks {
                    let file = ContextFile::from_block(block);
                    parts.insert(file.path(), file);
                }
                Self::Bundle(parts)
            }
        }
    }

    pub fn to_blocks(&self) -> Vec<Block> {
        match self {
            Self::Sequential(files) => files.iter().map(ContextFile::to_block).collect(),
            Self::Bundle(parts) => parts.values().map(ContextFile::to_block).collect(),
        }
    }

    pub fn is_empty(&self) -> bool {
        match self {
            Self::Sequential(files) => files.is_empty(),
            Self::Bundle(parts) => parts.is_empty(),
        }
    }

    pub fn len(&self) -> usize {
        match self {
            Self::Sequential(files) => files.len(),
            Self::Bundle(parts) => parts.len(),
        }
    }
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Compiled {
    pub choice: DialogueChoice,
    pub strategy: ContextStrategy,
    pub total_price: u64,
}

impl Compiled {
    /// 兼容旧调用：策略展开为有序块（Bundle 按 path 字典序）。
    pub fn blocks(&self) -> Vec<Block> {
        self.strategy.to_blocks()
    }
}

/// 预算只按 body 字节计；角色与命中/计价无关（命中在 model 边车 Hit/Miss）。
pub fn price(_role: Role, bytes: usize) -> u64 {
    bytes as u64
}

pub fn block_price(block: &Block) -> u64 {
    price(block.role, block.body.len())
}

/// 单对话字节预算截断用。多 session / prefix / batch 在边车 `crates/reassay-model` 的
/// `greedy` 里做——这里只负责单轮。
pub fn greedy_choice(existing: &[Block], budget: u64, new_user_bytes: usize) -> DialogueChoice {
    let reuse = existing
        .iter()
        .map(block_price)
        .fold(0u64, u64::saturating_add)
        .saturating_add(price(Role::User, new_user_bytes));
    if reuse <= budget {
        DialogueChoice::Reuse
    } else {
        DialogueChoice::Fresh
    }
}

pub fn compile(existing: &[Block], budget: u64, new_user: &str) -> Compiled {
    compile_ordered(existing, budget, new_user, OrderKind::Fixed)
}

pub fn compile_ordered(
    existing: &[Block],
    budget: u64,
    new_user: &str,
    order: OrderKind,
) -> Compiled {
    let choice = greedy_choice(existing, budget, new_user.len());
    let mut blocks = match choice {
        DialogueChoice::Reuse => existing.to_vec(),
        DialogueChoice::Fresh => Vec::new(),
    };
    while total_price(&blocks).saturating_add(price(Role::User, new_user.len())) > budget {
        if !drop_most_expensive_exchangeable(&mut blocks) {
            break;
        }
    }
    let total_price = total_price(&blocks).saturating_add(price(Role::User, new_user.len()));
    Compiled {
        choice,
        strategy: ContextStrategy::from_blocks(&blocks, order),
        total_price,
    }
}

pub fn render(blocks: &[Block], new_user: Option<&str>) -> String {
    render_strategy(
        &ContextStrategy::from_blocks(blocks, OrderKind::Fixed),
        new_user,
    )
}

pub fn render_strategy(strategy: &ContextStrategy, new_user: Option<&str>) -> String {
    let mut out = String::new();
    match strategy {
        ContextStrategy::Sequential(files) => {
            out.push_str("order\tfixed\n");
            for file in files {
                out.push_str(file.role.as_str());
                out.push('\t');
                out.push_str(&file.body.replace('\n', "\\n"));
                out.push('\n');
            }
        }
        ContextStrategy::Bundle(parts) => {
            out.push_str("order\tfree\n");
            for (key, file) in parts {
                out.push_str(key);
                out.push('\t');
                out.push_str(file.role.as_str());
                out.push('\t');
                out.push_str(&file.body.replace('\n', "\\n"));
                out.push('\n');
            }
        }
    }
    if let Some(user) = new_user {
        out.push_str("user\t");
        out.push_str(&user.replace('\n', "\\n"));
        out.push('\n');
    }
    out
}

fn total_price(blocks: &[Block]) -> u64 {
    blocks
        .iter()
        .map(block_price)
        .fold(0u64, u64::saturating_add)
}

fn drop_most_expensive_exchangeable(blocks: &mut Vec<Block>) -> bool {
    let Some((index, _)) = blocks
        .iter()
        .enumerate()
        .filter(|(_, block)| block.role != Role::System)
        .max_by_key(|(_, block)| block_price(block))
    else {
        return false;
    };
    blocks.remove(index);
    true
}

#[cfg(test)]
mod tests {
    use super::*;

    fn block(seq: u64, role: Role, body: &str) -> Block {
        Block {
            dialogue: "main".into(),
            seq,
            role,
            body: body.into(),
        }
    }

    #[test]
    fn green_reuse_when_under_budget() {
        let existing = vec![block(1, Role::User, "a"), block(2, Role::Assistant, "b")];
        let compiled = compile(&existing, 100, "next");
        assert_eq!(compiled.choice, DialogueChoice::Reuse);
        assert_eq!(compiled.strategy.len(), 2);
        assert_eq!(compiled.strategy.order(), OrderKind::Fixed);
    }

    #[test]
    fn green_fresh_when_reuse_exceeds_budget() {
        let existing = vec![block(1, Role::User, &"x".repeat(50))];
        let compiled = compile(&existing, 20, "y");
        assert_eq!(compiled.choice, DialogueChoice::Fresh);
        assert!(compiled.strategy.is_empty());
    }

    #[test]
    fn green_free_order_bundles_by_path() {
        let existing = vec![block(2, Role::Assistant, "b"), block(1, Role::User, "a")];
        let compiled = compile_ordered(&existing, 100, "next", OrderKind::Free);
        match &compiled.strategy {
            ContextStrategy::Bundle(parts) => {
                let keys: Vec<_> = parts.keys().cloned().collect();
                assert_eq!(
                    keys,
                    vec![
                        "ctx/main/000001.user".to_string(),
                        "ctx/main/000002.assistant".to_string(),
                    ]
                );
            }
            ContextStrategy::Sequential(_) => panic!("expected bundle"),
        }
        let rendered = render_strategy(&compiled.strategy, Some("next"));
        assert!(rendered.starts_with("order\tfree\n"));
        assert!(rendered.contains("ctx/main/000001.user\tuser\ta\n"));
    }

    #[test]
    fn green_price_is_role_agnostic_bytes_only() {
        let bytes = 99usize;
        assert_eq!(price(Role::System, bytes), bytes as u64);
        assert_eq!(price(Role::User, bytes), bytes as u64);
        assert_eq!(price(Role::Assistant, bytes), bytes as u64);
        assert_eq!(price(Role::Tool, bytes), bytes as u64);
        assert_eq!(price(Role::System, 0), 0);
    }

    #[test]
    fn green_render_with_and_without_new_user() {
        let existing = vec![
            block(1, Role::System, "line1\nline2"),
            block(2, Role::User, "hi"),
        ];
        let without = render(&existing, None);
        assert_eq!(without, "order\tfixed\nsystem\tline1\\nline2\nuser\thi\n");
        let with = render(&existing, Some("ask\nnow"));
        assert_eq!(
            with,
            "order\tfixed\nsystem\tline1\\nline2\nuser\thi\nuser\task\\nnow\n"
        );
        assert_eq!(render(&[], Some("solo")), "order\tfixed\nuser\tsolo\n");
    }

    #[test]
    fn green_compile_drops_exchangeable_keeps_system() {
        let mut blocks = vec![
            block(1, Role::System, "sys"),
            block(2, Role::Tool, &"t".repeat(40)),
            block(3, Role::User, "u"),
        ];
        assert!(drop_most_expensive_exchangeable(&mut blocks));
        assert_eq!(blocks.len(), 2);
        assert_eq!(blocks[0].role, Role::System);
        assert_eq!(blocks[1].role, Role::User);

        let existing = vec![
            block(1, Role::System, "sys"),
            block(2, Role::Tool, &"t".repeat(40)),
        ];
        let over = block_price(&existing[0])
            .saturating_add(block_price(&existing[1]))
            .saturating_add(price(Role::User, 1));
        let compiled = compile(&existing, over.saturating_sub(1), "n");
        assert_eq!(compiled.choice, DialogueChoice::Fresh);
        assert!(compiled.strategy.is_empty());
        assert_eq!(compiled.total_price, price(Role::User, 1));
    }

    #[test]
    fn red_compile_cannot_drop_system_when_only_system_remains() {
        let existing = vec![block(1, Role::System, &"s".repeat(80))];
        let budget = 1;
        let compiled = compile(&existing, budget, "yy");
        assert_eq!(compiled.choice, DialogueChoice::Fresh);
        assert!(compiled.strategy.is_empty());
        assert!(
            compiled.total_price > budget,
            "cannot trim system; priced new user alone still exceeds budget"
        );
    }

    #[test]
    fn red_drop_most_expensive_only_system_returns_false() {
        let mut blocks = vec![block(1, Role::System, "only")];
        assert!(!drop_most_expensive_exchangeable(&mut blocks));
        assert_eq!(blocks.len(), 1);
    }
}
