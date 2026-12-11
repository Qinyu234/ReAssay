use reassay_path::RelPath;
use sha2::{Digest, Sha256};
use std::fs;
use std::path::{Path, PathBuf};

use crate::error::{io_at, FsError};
use crate::types::{Entry, StatInfo, TextMatch, TextWindow};

/// Join a validated relative path onto a root without any host-path escape.
pub fn resolve(base: &Path, path: &RelPath) -> PathBuf {
    let mut out = base.to_path_buf();
    for segment in path.segments() {
        out.push(segment);
    }
    out
}

/// Resolve a path that must already exist, rejecting any symlink component.
///
/// Symlinks are leaf nodes: `stat` and `ls` report them, but no other atom may
/// follow one. Every component is checked before the caller opens the leaf.
fn resolve_existing(base: &Path, path: &RelPath) -> Result<PathBuf, FsError> {
    let mut host = base.to_path_buf();
    if fs::symlink_metadata(base).is_ok_and(|metadata| metadata.file_type().is_symlink()) {
        return Err(FsError::WrongKind(path.as_str().to_string()));
    }
    for segment in path.segments() {
        host.push(segment);
        let metadata = fs::symlink_metadata(&host).map_err(|error| io_at(path, error))?;
        if metadata.file_type().is_symlink() {
            return Err(FsError::WrongKind(path.as_str().to_string()));
        }
    }
    Ok(host)
}

#[cfg(unix)]
fn is_exec(metadata: &fs::Metadata) -> bool {
    use std::os::unix::fs::PermissionsExt;
    metadata.permissions().mode() & 0o111 != 0
}

#[cfg(not(unix))]
fn is_exec(_metadata: &fs::Metadata) -> bool {
    false
}

/// `stat`
pub fn stat(base: &Path, path: &RelPath) -> Result<StatInfo, FsError> {
    let host = resolve(base, path);
    let metadata = fs::symlink_metadata(&host).map_err(|error| io_at(path, error))?;
    let file_type = metadata.file_type();
    let kind = if file_type.is_symlink() {
        "symlink"
    } else if file_type.is_dir() {
        "dir"
    } else if file_type.is_file() {
        "file"
    } else {
        "other"
    };
    let mtime_ms = metadata
        .modified()
        .ok()
        .and_then(|time| time.duration_since(std::time::UNIX_EPOCH).ok())
        .map_or(0, |duration| {
            u64::try_from(duration.as_millis()).unwrap_or(0)
        });
    Ok(StatInfo {
        kind,
        size: metadata.len(),
        exec: is_exec(&metadata),
        mtime_ms,
    })
}

/// `cat` with an optional logical window.
///
/// Lines are split on `\n`; a trailing `\r` is not part of the line.
pub fn cat(
    base: &Path,
    path: &RelPath,
    line: Option<u32>,
    char_offset: Option<u32>,
    chars: Option<u32>,
) -> Result<TextWindow, FsError> {
    let host = resolve_existing(base, path)?;
    let metadata = fs::metadata(&host).map_err(|error| io_at(path, error))?;
    if metadata.is_dir() {
        return Err(FsError::WrongKind(path.as_str().to_string()));
    }
    let bytes = fs::read(&host).map_err(|error| io_at(path, error))?;
    let start_line = line.unwrap_or(1).max(1);

    if char_offset.is_none() && chars.is_none() {
        let text = String::from_utf8_lossy(&bytes);
        let kept: Vec<&str> = text
            .split('\n')
            .enumerate()
            .filter(|(index, _)| (index + 1) as u32 >= start_line)
            .map(|(_, line_text)| line_text)
            .collect();
        return Ok(TextWindow {
            start_line,
            bytes: kept.join("\n").into_bytes(),
        });
    }

    let text = String::from_utf8_lossy(&bytes).to_string();
    let target: &str = text
        .split('\n')
        .nth((start_line - 1) as usize)
        .ok_or_else(|| FsError::NotFound(path.as_str().to_string()))?;
    let offset = char_offset.unwrap_or(0) as usize;
    let wanted: Vec<char> = target.chars().skip(offset).collect();
    let take = chars.map_or(wanted.len(), |count| count as usize);
    let slice: String = wanted.into_iter().take(take).collect();
    Ok(TextWindow {
        start_line,
        bytes: slice.into_bytes(),
    })
}

/// `ls`, sorted by name bytes.
pub fn ls(base: &Path, dir: &RelPath, limit: Option<u32>) -> Result<Vec<Entry>, FsError> {
    let host = resolve_existing(base, dir)?;
    let metadata = fs::metadata(&host).map_err(|error| io_at(dir, error))?;
    if !metadata.is_dir() {
        return Err(FsError::WrongKind(dir.as_str().to_string()));
    }
    let cap = limit.map_or(usize::MAX, |value| value as usize);
    let mut entries = Vec::new();
    for item in fs::read_dir(&host).map_err(|error| io_at(dir, error))? {
        let item = item.map_err(|error| io_at(dir, error))?;
        if entries.len() >= cap {
            break;
        }
        let name = item.file_name().to_string_lossy().to_string();
        if RelPath::parse(&name).is_err() {
            continue;
        }
        let file_type = item.file_type().map_err(|error| io_at(dir, error))?;
        let kind = if file_type.is_symlink() {
            "symlink"
        } else if file_type.is_dir() {
            "dir"
        } else {
            "file"
        };
        let size = item.metadata().map_or(0, |meta| meta.len());
        entries.push(Entry { name, kind, size });
    }
    entries.sort_by(|left, right| left.name.cmp(&right.name));
    Ok(entries)
}

/// Literal `grep`. Recursive mode walks below `path` and skips `.git` and `.reassay`.
pub fn grep_literal(
    base: &Path,
    path: &RelPath,
    pattern: &str,
    recursive: bool,
    ignore_case: bool,
    max_matches: u32,
) -> Result<Vec<TextMatch>, FsError> {
    if pattern.is_empty() {
        return Err(FsError::InvalidPattern(pattern.to_string()));
    }
    let _ = resolve_existing(base, path)?;
    let mut out = Vec::new();
    let needle = if ignore_case {
        pattern.to_lowercase()
    } else {
        pattern.to_string()
    };
    grep_inner(
        base,
        path,
        &needle,
        ignore_case,
        recursive,
        max_matches,
        &mut out,
    )?;
    Ok(out)
}

fn grep_inner(
    base: &Path,
    path: &RelPath,
    needle: &str,
    ignore_case: bool,
    recursive: bool,
    max_matches: u32,
    out: &mut Vec<TextMatch>,
) -> Result<(), FsError> {
    if out.len() >= max_matches as usize {
        return Ok(());
    }
    let host = resolve(base, path);
    let metadata = fs::symlink_metadata(&host).map_err(|error| io_at(path, error))?;
    if metadata.file_type().is_symlink() {
        return Ok(());
    }
    if metadata.is_dir() {
        if !recursive {
            return Err(FsError::WrongKind(path.as_str().to_string()));
        }
        for item in fs::read_dir(&host).map_err(|error| io_at(path, error))? {
            if out.len() >= max_matches as usize {
                return Ok(());
            }
            let item = item.map_err(|error| io_at(path, error))?;
            let name = item.file_name().to_string_lossy().to_string();
            if name == ".git" || name == ".reassay" {
                continue;
            }
            let child = path.join(&name)?;
            let file_type = item.file_type().map_err(|error| io_at(path, error))?;
            if file_type.is_symlink() {
                continue;
            }
            grep_inner(
                base,
                &child,
                needle,
                ignore_case,
                recursive,
                max_matches,
                out,
            )?;
        }
        return Ok(());
    }

    let bytes = fs::read(&host).map_err(|error| io_at(path, error))?;
    let text = String::from_utf8_lossy(&bytes);
    for (index, line) in text.split('\n').enumerate() {
        if out.len() >= max_matches as usize {
            break;
        }
        let haystack = if ignore_case {
            line.to_lowercase()
        } else {
            line.to_string()
        };
        if haystack.contains(needle) {
            out.push(TextMatch {
                path: path.as_str().to_string(),
                line: (index + 1) as u32,
                text: line.trim_end_matches('\r').to_string(),
            });
        }
    }
    Ok(())
}

/// `sha256sum`
pub fn sha256_file(base: &Path, path: &RelPath) -> Result<[u8; 32], FsError> {
    let host = resolve_existing(base, path)?;
    let bytes = fs::read(&host).map_err(|error| io_at(path, error))?;
    let mut hasher = Sha256::new();
    hasher.update(&bytes);
    Ok(hasher.finalize().into())
}

/// Match one entry name against a bounded glob.
///
/// Supports `*` (any run of characters within one name) and `?` (one
/// character); everything else matches literally. No path separator or
/// recursive wildcard is recognized here.
pub fn glob_match(name: &str, pattern: &str) -> bool {
    let name_chars: Vec<char> = name.chars().collect();
    let pattern_chars: Vec<char> = pattern.chars().collect();
    let mut name_idx = 0usize;
    let mut pat_idx = 0usize;
    let mut star_name: Option<usize> = None;
    let mut star_pat: Option<usize> = None;

    while name_idx < name_chars.len() {
        let Some(&pat) = pattern_chars.get(pat_idx) else {
            let Some(star) = star_name else {
                return false;
            };
            name_idx = star + 1;
            star_name = Some(name_idx);
            pat_idx = star_pat.unwrap_or(pat_idx);
            continue;
        };
        if pat == '*' {
            star_name = Some(name_idx);
            star_pat = Some(pat_idx + 1);
            pat_idx += 1;
            continue;
        }
        if pat == '?' || name_chars[name_idx] == pat {
            name_idx += 1;
            pat_idx += 1;
            continue;
        }
        let Some(star) = star_name else {
            return false;
        };
        name_idx = star + 1;
        star_name = Some(name_idx);
        pat_idx = star_pat.unwrap_or(pat_idx);
    }
    pattern_chars[pat_idx..].iter().all(|c| *c == '*')
}

/// Bounded `find`: entries under `dir` whose name matches `pattern`.
///
/// Symlinks and `.git` / `.reassay` folders are skipped. Results are capped by
/// `limit`; a recursive walk below `dir` happens only when `recursive` is set.
pub fn find(
    base: &Path,
    dir: &RelPath,
    pattern: &str,
    recursive: bool,
    limit: Option<u32>,
) -> Result<Vec<Entry>, FsError> {
    if pattern.is_empty() {
        return Err(FsError::InvalidPattern(pattern.to_string()));
    }
    let _ = resolve_existing(base, dir)?;
    let cap = limit.map_or(usize::MAX, |value| value as usize);
    let mut out: Vec<Entry> = Vec::new();
    find_inner(base, dir, pattern, recursive, "", cap, &mut out)?;
    Ok(out)
}

fn find_inner(
    base: &Path,
    dir: &RelPath,
    pattern: &str,
    recursive: bool,
    prefix: &str,
    cap: usize,
    out: &mut Vec<Entry>,
) -> Result<(), FsError> {
    if out.len() >= cap {
        return Ok(());
    }
    let host = resolve(base, dir);
    let metadata = fs::metadata(&host).map_err(|error| io_at(dir, error))?;
    if metadata.is_file() {
        if glob_match(dir.as_str(), pattern) {
            out.push(Entry {
                name: dir.as_str().to_string(),
                kind: "file",
                size: metadata.len(),
            });
        }
        return Ok(());
    }
    if !metadata.is_dir() {
        return Err(FsError::WrongKind(dir.as_str().to_string()));
    }
    for item in fs::read_dir(&host).map_err(|error| io_at(dir, error))? {
        if out.len() >= cap {
            return Ok(());
        }
        let item = item.map_err(|error| io_at(dir, error))?;
        let name = item.file_name().to_string_lossy().to_string();
        if name == ".git" || name == ".reassay" {
            continue;
        }
        let file_type = item.file_type().map_err(|error| io_at(dir, error))?;
        if file_type.is_symlink() {
            continue;
        }
        let child = dir.join(&name)?;
        let rel = if prefix.is_empty() {
            name.clone()
        } else {
            format!("{prefix}/{name}")
        };
        let kind = if file_type.is_dir() { "dir" } else { "file" };
        if glob_match(&name, pattern) {
            out.push(Entry {
                name: rel.clone(),
                kind,
                size: item.metadata().map_or(0, |meta| meta.len()),
            });
        }
        if recursive && file_type.is_dir() {
            find_inner(base, &child, pattern, recursive, &rel, cap, out)?;
        }
    }
    Ok(())
}
