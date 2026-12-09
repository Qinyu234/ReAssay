use reassay_path::RelPath;
use std::fs;
use std::io::Write;
use std::path::Path;

use crate::atoms::resolve;
use crate::error::{io_at, FsError};

/// Recorded inverse for one applied atom, enough to roll the target back.
#[derive(Debug, Clone)]
pub enum Inverse {
    /// Restore a file to its prior bytes; `prior = None` means it did not exist.
    RestoreFile {
        path: RelPath,
        prior: Option<Vec<u8>>,
    },
    /// Move a node back to its original path.
    MoveBack { src: RelPath, dst: RelPath },
    /// Remove a directory created by the atom.
    RemoveDir { path: RelPath },
    /// Recreate an empty directory removed by the atom.
    MakeDir { path: RelPath },
    /// Restore the executable bit to its prior value.
    RestoreExec { path: RelPath, was_exec: bool },
}

/// Create or replace one file. Appends when `append` is set.
pub fn tee(
    base: &Path,
    path: &RelPath,
    content: &[u8],
    append: bool,
    create_parents: bool,
    expect_absent: bool,
) -> Result<Inverse, FsError> {
    let host = resolve(base, path);
    let prior = fs::read(&host).ok();
    if expect_absent && prior.is_some() {
        return Err(FsError::Exists(path.as_str().to_string()));
    }
    let next = match (append, &prior) {
        (true, Some(old)) => [old.as_slice(), content].concat(),
        _ => content.to_vec(),
    };
    if create_parents {
        if let Some(parent) = host.parent() {
            fs::create_dir_all(parent).map_err(|error| io_at(path, error))?;
        }
    }
    write_atomic(&host, &next, path)?;
    Ok(Inverse::RestoreFile {
        path: path.clone(),
        prior,
    })
}

/// Replace exact bytes. Unique by default; `all` replaces every match.
pub fn sed(
    base: &Path,
    path: &RelPath,
    old: &[u8],
    new: &[u8],
    all: bool,
) -> Result<Inverse, FsError> {
    let host = resolve(base, path);
    let prior = fs::read(&host).map_err(|error| io_at(path, error))?;
    if old.is_empty() {
        return Err(FsError::WrongKind(path.as_str().to_string()));
    }
    let next = replace_bytes(&prior, old, new, all);
    if next == prior {
        return Err(FsError::NotFound(path.as_str().to_string()));
    }
    write_atomic(&host, &next, path)?;
    Ok(Inverse::RestoreFile {
        path: path.clone(),
        prior: Some(prior),
    })
}

/// Insert exact text at one line and byte offset.
pub fn sed_insert(
    base: &Path,
    path: &RelPath,
    line: u32,
    char_offset: u32,
    text: &[u8],
) -> Result<Inverse, FsError> {
    let host = resolve(base, path);
    let prior = fs::read(&host).map_err(|error| io_at(path, error))?;
    let mut lines: Vec<Vec<u8>> = prior
        .split(|byte| *byte == b'\n')
        .map(<[u8]>::to_vec)
        .collect();
    let index = line_index(path, line)?;
    let target = lines
        .get_mut(index)
        .ok_or_else(|| FsError::NotFound(path.as_str().to_string()))?;
    let offset = (char_offset as usize).min(target.len());
    let mut rebuilt: Vec<u8> = target[..offset].to_vec();
    rebuilt.extend_from_slice(text);
    rebuilt.extend_from_slice(&target[offset..]);
    *target = rebuilt;
    let next = join_lines(&lines);
    write_atomic(&host, &next, path)?;
    Ok(Inverse::RestoreFile {
        path: path.clone(),
        prior: Some(prior),
    })
}

/// Delete one character range from one line.
pub fn sed_delete(
    base: &Path,
    path: &RelPath,
    line: u32,
    char_offset: u32,
    count: u32,
) -> Result<Inverse, FsError> {
    let host = resolve(base, path);
    let prior = fs::read(&host).map_err(|error| io_at(path, error))?;
    let mut lines: Vec<Vec<u8>> = prior
        .split(|byte| *byte == b'\n')
        .map(<[u8]>::to_vec)
        .collect();
    let index = line_index(path, line)?;
    let target = lines
        .get_mut(index)
        .ok_or_else(|| FsError::NotFound(path.as_str().to_string()))?;
    let start = (char_offset as usize).min(target.len());
    let end = (start + count as usize).min(target.len());
    let mut rebuilt: Vec<u8> = target[..start].to_vec();
    rebuilt.extend_from_slice(&target[end..]);
    *target = rebuilt;
    let next = join_lines(&lines);
    write_atomic(&host, &next, path)?;
    Ok(Inverse::RestoreFile {
        path: path.clone(),
        prior: Some(prior),
    })
}

/// Remove one file, symlink, or empty directory.
pub fn rm(base: &Path, path: &RelPath) -> Result<Inverse, FsError> {
    let host = resolve(base, path);
    let metadata = fs::symlink_metadata(&host).map_err(|error| io_at(path, error))?;
    if metadata.is_dir() {
        let entries = fs::read_dir(&host).map_err(|error| io_at(path, error))?;
        if entries.count() > 0 {
            return Err(FsError::NotEmpty(path.as_str().to_string()));
        }
        fs::remove_dir(&host).map_err(|error| io_at(path, error))?;
        Ok(Inverse::MakeDir { path: path.clone() })
    } else {
        let prior = fs::read(&host).unwrap_or_default();
        fs::remove_file(&host).map_err(|error| io_at(path, error))?;
        Ok(Inverse::RestoreFile {
            path: path.clone(),
            prior: Some(prior),
        })
    }
}

/// Move or rename one node. Never overwrites an existing destination.
pub fn mv(base: &Path, src: &RelPath, dst: &RelPath) -> Result<Inverse, FsError> {
    let src_host = resolve(base, src);
    let dst_host = resolve(base, dst);
    if dst_host.exists() {
        return Err(FsError::Exists(dst.as_str().to_string()));
    }
    fs::rename(&src_host, &dst_host).map_err(|error| io_at(src, error))?;
    Ok(Inverse::MoveBack {
        src: src.clone(),
        dst: dst.clone(),
    })
}

/// Create one directory; its parent must already exist.
pub fn mkdir(base: &Path, dir: &RelPath) -> Result<Inverse, FsError> {
    let host = resolve(base, dir);
    if host.exists() {
        return Err(FsError::Exists(dir.as_str().to_string()));
    }
    if let Some(parent) = host.parent() {
        if !parent.is_dir() {
            return Err(FsError::NotFound(dir.as_str().to_string()));
        }
    }
    fs::create_dir(&host).map_err(|error| io_at(dir, error))?;
    Ok(Inverse::RemoveDir { path: dir.clone() })
}

/// Remove one empty directory.
pub fn rmdir(base: &Path, dir: &RelPath) -> Result<Inverse, FsError> {
    let host = resolve(base, dir);
    if !host.is_dir() {
        return Err(FsError::WrongKind(dir.as_str().to_string()));
    }
    let entries = fs::read_dir(&host).map_err(|error| io_at(dir, error))?;
    if entries.count() > 0 {
        return Err(FsError::NotEmpty(dir.as_str().to_string()));
    }
    fs::remove_dir(&host).map_err(|error| io_at(dir, error))?;
    Ok(Inverse::MakeDir { path: dir.clone() })
}

/// Set or clear the executable bit on one regular file.
pub fn chmod(base: &Path, path: &RelPath, exec: bool) -> Result<Inverse, FsError> {
    let host = resolve(base, path);
    let was_exec = is_exec(&host)?;
    set_exec(&host, exec)?;
    Ok(Inverse::RestoreExec {
        path: path.clone(),
        was_exec,
    })
}

/// Create an empty file when absent; leave existing bytes unchanged when present.
pub fn touch(base: &Path, path: &RelPath) -> Result<Inverse, FsError> {
    let host = resolve(base, path);
    if let Ok(bytes) = fs::read(&host) {
        return Ok(Inverse::RestoreFile {
            path: path.clone(),
            prior: Some(bytes),
        });
    }
    if let Some(parent) = host.parent() {
        fs::create_dir_all(parent).map_err(|error| io_at(path, error))?;
    }
    fs::write(&host, b"").map_err(|error| io_at(path, error))?;
    Ok(Inverse::RestoreFile {
        path: path.clone(),
        prior: None,
    })
}

/// Truncate one file to `size` bytes, padding with zeros when shorter.
pub fn truncate(base: &Path, path: &RelPath, size: u64) -> Result<Inverse, FsError> {
    let host = resolve(base, path);
    let prior = fs::read(&host).map_err(|error| io_at(path, error))?;
    let mut next = prior.clone();
    next.resize(size as usize, 0);
    write_atomic(&host, &next, path)?;
    Ok(Inverse::RestoreFile {
        path: path.clone(),
        prior: Some(prior),
    })
}

/// Copy one regular file to a new path. Never overwrites an existing target.
pub fn cp(base: &Path, src: &RelPath, dst: &RelPath) -> Result<Inverse, FsError> {
    let src_host = resolve(base, src);
    let dst_host = resolve(base, dst);
    if dst_host.exists() {
        return Err(FsError::Exists(dst.as_str().to_string()));
    }
    let bytes = fs::read(&src_host).map_err(|error| io_at(src, error))?;
    if let Some(parent) = dst_host.parent() {
        fs::create_dir_all(parent).map_err(|error| io_at(dst, error))?;
    }
    write_atomic(&dst_host, &bytes, dst)?;
    Ok(Inverse::RestoreFile {
        path: dst.clone(),
        prior: None,
    })
}

/// Roll back every recorded inverse, newest first.
pub fn compensate(base: &Path, inverses: &[Inverse]) -> Result<(), FsError> {
    for inverse in inverses.iter().rev() {
        match inverse {
            Inverse::RestoreFile { path, prior } => restore_file(base, path, prior.as_deref())?,
            Inverse::MoveBack { src, dst } => {
                fs::rename(resolve(base, dst), resolve(base, src))
                    .map_err(|error| io_at(src, error))?;
            }
            Inverse::RemoveDir { path } => {
                fs::remove_dir(resolve(base, path)).map_err(|error| io_at(path, error))?;
            }
            Inverse::MakeDir { path } => {
                fs::create_dir(resolve(base, path)).map_err(|error| io_at(path, error))?;
            }
            Inverse::RestoreExec { path, was_exec } => set_exec(&resolve(base, path), *was_exec)?,
        }
    }
    Ok(())
}

fn restore_file(base: &Path, path: &RelPath, prior: Option<&[u8]>) -> Result<(), FsError> {
    let host = resolve(base, path);
    if let Some(bytes) = prior {
        write_atomic(&host, bytes, path)
    } else {
        if host.exists() {
            fs::remove_file(&host).map_err(|error| io_at(path, error))?;
        }
        Ok(())
    }
}

/// Write a sibling temp file then rename over the target, so a failed write
/// leaves the existing bytes intact.
fn write_atomic(host: &Path, bytes: &[u8], path: &RelPath) -> Result<(), FsError> {
    let parent = host
        .parent()
        .ok_or_else(|| FsError::NotFound(path.as_str().to_string()))?;
    let stamp = std::time::SystemTime::now()
        .duration_since(std::time::UNIX_EPOCH)
        .map_or(0, |duration| duration.as_nanos());
    let temp = parent.join(format!(".reassay-tmp-{stamp}"));
    {
        let mut file = fs::File::create(&temp).map_err(|error| io_at(path, error))?;
        file.write_all(bytes).map_err(|error| io_at(path, error))?;
        file.flush().map_err(|error| io_at(path, error))?;
    }
    fs::rename(&temp, host).map_err(|error| {
        let _ = fs::remove_file(&temp);
        io_at(path, error)
    })?;
    Ok(())
}

fn join_lines(lines: &[Vec<u8>]) -> Vec<u8> {
    let mut out = Vec::new();
    for (index, line) in lines.iter().enumerate() {
        if index > 0 {
            out.push(b'\n');
        }
        out.extend_from_slice(line);
    }
    out
}

fn line_index(path: &RelPath, line: u32) -> Result<usize, FsError> {
    line.checked_sub(1)
        .map(|index| index as usize)
        .ok_or_else(|| FsError::NotFound(path.as_str().to_string()))
}

fn replace_bytes(hay: &[u8], old: &[u8], new: &[u8], all: bool) -> Vec<u8> {
    let mut out = Vec::with_capacity(hay.len());
    let mut cursor = 0;
    let mut replaced = false;
    while let Some(relative) = hay[cursor..]
        .windows(old.len())
        .position(|window| window == old)
    {
        let start = cursor + relative;
        out.extend_from_slice(&hay[cursor..start]);
        out.extend_from_slice(new);
        cursor = start + old.len();
        replaced = true;
        if !all {
            break;
        }
    }
    out.extend_from_slice(&hay[cursor..]);
    if !replaced {
        return hay.to_vec();
    }
    out
}

#[cfg(unix)]
fn is_exec(host: &Path) -> Result<bool, FsError> {
    use std::os::unix::fs::PermissionsExt;
    let metadata = fs::metadata(host).map_err(|error| io_path(host, error))?;
    Ok(metadata.permissions().mode() & 0o111 != 0)
}

#[cfg(not(unix))]
#[allow(clippy::unnecessary_wraps)]
fn is_exec(_host: &Path) -> Result<bool, FsError> {
    Ok(false)
}

#[cfg(unix)]
fn set_exec(host: &Path, exec: bool) -> Result<(), FsError> {
    use std::os::unix::fs::PermissionsExt;
    let metadata = fs::metadata(host).map_err(|error| io_path(host, error))?;
    let mode = if exec {
        metadata.permissions().mode() | 0o111
    } else {
        metadata.permissions().mode() & !0o111
    };
    fs::set_permissions(host, fs::Permissions::from_mode(mode))
        .map_err(|error| io_path(host, error))
}

#[cfg(not(unix))]
#[allow(clippy::unnecessary_wraps)]
fn set_exec(_host: &Path, _exec: bool) -> Result<(), FsError> {
    Ok(())
}

#[cfg(unix)]
fn io_path(host: &Path, error: std::io::Error) -> FsError {
    FsError::Io {
        path: host.to_string_lossy().to_string(),
        source: error,
    }
}
