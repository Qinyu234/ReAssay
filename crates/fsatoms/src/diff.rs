use crate::types::Hunk;

/// Line diff, single hunk: the minimal region that differs between two texts.
pub fn diff_text(old: &[u8], new: &[u8]) -> Option<Hunk> {
    let old_text = String::from_utf8_lossy(old).to_string();
    let new_text = String::from_utf8_lossy(new).to_string();
    let old_lines: Vec<&str> = old_text.split('\n').collect();
    let new_lines: Vec<&str> = new_text.split('\n').collect();

    let mut prefix = 0;
    while prefix < old_lines.len()
        && prefix < new_lines.len()
        && old_lines[prefix] == new_lines[prefix]
    {
        prefix += 1;
    }

    let mut suffix = 0;
    while suffix < old_lines.len() - prefix
        && suffix < new_lines.len() - prefix
        && old_lines[old_lines.len() - 1 - suffix] == new_lines[new_lines.len() - 1 - suffix]
    {
        suffix += 1;
    }

    if prefix == old_lines.len() && prefix == new_lines.len() {
        return None;
    }

    let removed: Vec<String> = old_lines[prefix..old_lines.len() - suffix]
        .iter()
        .map(ToString::to_string)
        .collect();
    let added: Vec<String> = new_lines[prefix..new_lines.len() - suffix]
        .iter()
        .map(ToString::to_string)
        .collect();

    Some(Hunk {
        old_start: (prefix + 1) as u32,
        old_len: removed.len() as u32,
        new_start: (prefix + 1) as u32,
        new_len: added.len() as u32,
        removed,
        added,
    })
}
