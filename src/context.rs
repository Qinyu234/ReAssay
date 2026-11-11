use crate::message::{Block, Role};

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum DialogueChoice {
    Reuse,
    Fresh,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Compiled {
    pub choice: DialogueChoice,
    pub blocks: Vec<Block>,
    pub total_price: u64,
}

pub fn price(role: Role, bytes: usize) -> u64 {
    let n = bytes as u64;
    match role {
        Role::System => n.saturating_add(1) / 2,
        Role::User => n.saturating_add(1),
        Role::Assistant => n.saturating_add(1),
        Role::Tool => n.saturating_mul(2).saturating_add(1),
    }
}

pub fn block_price(block: &Block) -> u64 {
    price(block.role, block.body.len())
}

/// 单对话字节预算截断用。多 session / prefix / batch 见 `reassay-model::greedy`（ADR-0023）。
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
        blocks,
        total_price,
    }
}

pub fn render(blocks: &[Block], new_user: Option<&str>) -> String {
    let mut out = String::new();
    for block in blocks {
        out.push_str(block.role.as_str());
        out.push('\t');
        out.push_str(&block.body.replace('\n', "\\n"));
        out.push('\n');
    }
    if let Some(user) = new_user {
        out.push_str("user\t");
        out.push_str(&user.replace('\n', "\\n"));
        out.push('\n');
    }
    out
}

fn total_price(blocks: &[Block]) -> u64 {
    blocks.iter().map(block_price).fold(0u64, u64::saturating_add)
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
        assert_eq!(compiled.blocks.len(), 2);
    }

    #[test]
    fn green_fresh_when_reuse_exceeds_budget() {
        let existing = vec![block(1, Role::User, &"x".repeat(50))];
        let compiled = compile(&existing, 20, "y");
        assert_eq!(compiled.choice, DialogueChoice::Fresh);
        assert!(compiled.blocks.is_empty());
    }

    #[test]
    fn red_tool_blocks_cost_more_than_user() {
        assert!(price(Role::Tool, 10) > price(Role::User, 10));
    }

    #[test]
    fn green_price_system_cheaper_than_user_assistant() {
        let bytes = 99usize;
        let system = price(Role::System, bytes);
        assert_eq!(system, (bytes as u64 + 1) / 2);
        assert!(system < price(Role::User, bytes));
        assert!(system < price(Role::Assistant, bytes));
        assert_eq!(price(Role::System, 0), 0);
    }

    #[test]
    fn green_render_with_and_without_new_user() {
        let existing = vec![
            block(1, Role::System, "line1\nline2"),
            block(2, Role::User, "hi"),
        ];
        let without = render(&existing, None);
        assert_eq!(without, "system\tline1\\nline2\nuser\thi\n");
        let with = render(&existing, Some("ask\nnow"));
        assert_eq!(
            with,
            "system\tline1\\nline2\nuser\thi\nuser\task\\nnow\n"
        );
        assert_eq!(render(&[], Some("solo")), "user\tsolo\n");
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
        assert!(compiled.blocks.is_empty());
        assert_eq!(compiled.total_price, price(Role::User, 1));
    }

    #[test]
    fn red_compile_cannot_drop_system_when_only_system_remains() {
        let existing = vec![block(1, Role::System, &"s".repeat(80))];
        let budget = 1;
        let compiled = compile(&existing, budget, "yy");
        assert_eq!(compiled.choice, DialogueChoice::Fresh);
        assert!(compiled.blocks.is_empty());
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
