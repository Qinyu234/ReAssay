//! REUSE 旁侧：[`fs_workspace.reuse/`](../fs_workspace.reuse/)（whiteout 契约摘要）。

use std::collections::BTreeMap;
use std::fs;
use std::io;
use std::path::{Component, Path, PathBuf};

pub struct FsWorkspace {
    root: PathBuf,
    /// 隐藏集的落脚处；必在子树之外（0009）。None＝无隐藏语义（旧行为）。
    hidden_root: Option<PathBuf>,
}

impl FsWorkspace {
    pub fn open(root: impl AsRef<Path>) -> io::Result<Self> {
        fs::create_dir_all(root.as_ref())?;
        let root = fs::canonicalize(root.as_ref())?;
        Ok(Self {
            root,
            hidden_root: None,
        })
    }

    /// 挂上隐藏集目录（状态根之下，子树之外）。
    pub fn set_hidden_root(&mut self, dir: impl Into<PathBuf>) -> io::Result<()> {
        let dir = dir.into();
        if dir.starts_with(&self.root) {
            return Err(io::Error::new(
                io::ErrorKind::InvalidInput,
                "hidden root must stay outside the subtree",
            ));
        }
        fs::create_dir_all(&dir)?;
        self.hidden_root = Some(dir);
        Ok(())
    }

    pub fn root(&self) -> &Path {
        &self.root
    }

    fn hidden_marker(&self, relative: &str) -> Option<PathBuf> {
        let dir = self.hidden_root.as_ref()?;
        let encoded = relative.replace('/', "__").replace('\\', "__");
        Some(dir.join(encoded))
    }

    /// 该路径当前是否不可见。无隐藏集时恒 false。
    pub fn is_hidden(&self, relative: &str) -> bool {
        self.hidden_marker(relative)
            .map(|path| path.exists())
            .unwrap_or(false)
    }

    pub fn has_hidden_root(&self) -> bool {
        self.hidden_root.is_some()
    }

    /// `rm`：把字节搬进隐藏集（世界之外），文件名在世界里消失。
    ///
    /// 不是「原地留标记」：留着字节的目录就不是空目录，`rm f; rmdir d` 会失败，
    /// 撤销 `mkdir` 也会失败——那是 bash 里再普通不过的两步。搬走是 rename，
    /// 同一卷上是 O(1)；跨卷时退回复制+删除。
    pub fn hide(&self, relative: &str) -> io::Result<()> {
        let marker = self
            .hidden_marker(relative)
            .ok_or_else(|| io::Error::new(io::ErrorKind::Unsupported, "no hidden root attached"))?;
        // 标记名把 `/` 编成 `__`，所以 marker 恒在隐藏根下——那个目录由
        // `set_hidden_root` 建好，这里不必每条指令再建/再 stat 一次。
        let source = self.resolve(relative, false)?;
        match self.check_regular_file(&source) {
            Ok(()) => {}
            // 已经不在世界里：再撤一次是恒等（`probe` 里两次撤销同一路径要这个）。
            Err(error) if error.kind() == io::ErrorKind::NotFound && marker.exists() => {
                return Ok(())
            }
            Err(error) => return Err(error),
        }
        match fs::rename(&source, &marker) {
            Ok(()) => Ok(()),
            Err(_) => {
                // 跨卷/被占用：复制过去再把原文件删掉，语义不变。
                fs::copy(&source, &marker)?;
                fs::remove_file(&source)
            }
        }
    }

    /// 撤销不可见标记（复原）：把字节搬回世界。
    pub fn unhide(&self, relative: &str) -> io::Result<()> {
        let marker = self
            .hidden_marker(relative)
            .ok_or_else(|| io::Error::new(io::ErrorKind::Unsupported, "no hidden root attached"))?;
        let target = self.resolve(relative, true)?;
        match fs::rename(&marker, &target) {
            Ok(()) => Ok(()),
            // 没有标记＝本来就在世界里。
            Err(error) if error.kind() == io::ErrorKind::NotFound => Ok(()),
            Err(_) => {
                fs::copy(&marker, &target)?;
                fs::remove_file(&marker)
            }
        }
    }

    /// 世界**重新获得**某个路径时，旧的隐藏标记必须消失（[R30]）。
    ///
    /// 删除＝搬进隐藏集；搬进去的字节属于「上一个文件」。同一个路径再被写出来
    /// 就是新文件，标记若留着，`read`／`list` 会继续把它当已删除，世界与链分家。
    /// 代价是：这条路径再也撤不回被删的那份旧字节——`fs.rm_undo` 会明确报
    /// "no hidden marker for restore"，而不是悄悄还原一份对不上的内容。
    fn clear_hidden_marker(&self, relative: &str) -> io::Result<()> {
        let Some(marker) = self.hidden_marker(relative) else {
            return Ok(());
        };
        match fs::remove_file(&marker) {
            Ok(()) => Ok(()),
            Err(error) if error.kind() == io::ErrorKind::NotFound => Ok(()),
            Err(error) => Err(error),
        }
    }

    pub fn read(&self, relative: &str) -> io::Result<String> {
        String::from_utf8(self.read_bytes(relative)?).map_err(|_| invalid_data("file is not utf-8"))
    }

    pub fn read_bytes(&self, relative: &str) -> io::Result<Vec<u8>> {
        if self.is_hidden(relative) {
            return Err(not_found("path is not visible"));
        }
        let path = self.resolve(relative, false)?;
        self.check_regular_file(&path)?;
        fs::read(path)
    }

    #[cfg(test)]
    pub fn write(&self, relative: &str, content: &str) -> io::Result<()> {
        self.write_bytes(relative, content.as_bytes())
    }

    pub fn write_bytes(&self, relative: &str, content: &[u8]) -> io::Result<()> {
        let path = self.resolve(relative, true)?;
        match fs::symlink_metadata(&path) {
            Ok(_) => self.check_regular_file(&path)?,
            Err(error) if error.kind() == io::ErrorKind::NotFound => {}
            Err(error) => return Err(error),
        }
        // 先清标记再写：写出去的是新文件，不再属于隐藏集里的旧字节。
        self.clear_hidden_marker(relative)?;
        fs::write(path, content)
    }

    pub fn remove(&self, relative: &str) -> io::Result<()> {
        let path = self.resolve(relative, false)?;
        self.check_regular_file(&path)?;
        fs::remove_file(path)
    }

    /// `mv`：rename，O(1)，不读不写字节。
    pub fn rename_path(&self, src: &str, dst: &str) -> io::Result<()> {
        let from = self.resolve(src, false)?;
        let to = self.resolve(dst, true)?;
        self.check_regular_file(&from)?;
        if fs::symlink_metadata(&to).is_ok() {
            return Err(io::Error::new(
                io::ErrorKind::AlreadyExists,
                "move destination already present",
            ));
        }
        self.clear_hidden_marker(dst)?;
        fs::rename(from, to)
    }

    /// `mkdir`。已存在同名为错，与 bash 一致；父目录不存在也报错（无 `-p`）。
    pub fn create_dir(&self, relative: &str) -> io::Result<()> {
        let name_error = || {
            io::Error::new(
                io::ErrorKind::NotFound,
                format!("mkdir: {relative}: parent directory missing (bash needs mkdir -p)"),
            )
        };
        let path = self.resolve(relative, false).map_err(|error| {
            if error.kind() == io::ErrorKind::NotFound {
                name_error()
            } else {
                error
            }
        })?;
        fs::create_dir(path).map_err(|error| {
            if error.kind() == io::ErrorKind::NotFound {
                name_error()
            } else {
                error
            }
        })
    }

    /// `rmdir`：只删空目录，与 bash 一致。
    pub fn remove_empty_dir(&self, relative: &str) -> io::Result<()> {
        let path = self.resolve(relative, false)?;
        fs::remove_dir(path)
    }

    pub fn is_dir(&self, relative: &str) -> io::Result<bool> {
        let path = self.resolve(relative, false)?;
        match fs::symlink_metadata(&path) {
            Ok(metadata) => Ok(metadata.is_dir()),
            Err(error) if error.kind() == io::ErrorKind::NotFound => Ok(false),
            Err(error) => Err(error),
        }
    }

    pub fn exists_file(&self, relative: &str) -> io::Result<bool> {
        if self.is_hidden(relative) {
            return Ok(false);
        }
        let path = match self.resolve(relative, false) {
            Ok(path) => path,
            Err(error) if error.kind() == io::ErrorKind::NotFound => return Ok(false),
            Err(error) => return Err(error),
        };
        match fs::symlink_metadata(&path) {
            Ok(_) => {
                self.check_regular_file(&path)?;
                Ok(true)
            }
            Err(error) if error.kind() == io::ErrorKind::NotFound => Ok(false),
            Err(error) => Err(error),
        }
    }

    pub fn snapshot(&self) -> io::Result<BTreeMap<String, Vec<u8>>> {
        let mut world = BTreeMap::new();
        for relative in self.list()? {
            world.insert(relative.clone(), self.read_bytes(&relative)?);
        }
        Ok(world)
    }

    pub fn list(&self) -> io::Result<Vec<String>> {
        let mut out = Vec::new();
        self.collect(&self.root, &self.root, &mut out)?;
        out.sort();
        Ok(out)
    }

    fn collect(&self, base: &Path, dir: &Path, out: &mut Vec<String>) -> io::Result<()> {
        for entry in fs::read_dir(dir)? {
            let entry = entry?;
            let path = entry.path();
            let metadata = fs::symlink_metadata(&path)?;
            if metadata.file_type().is_symlink() {
                continue;
            }
            if metadata.is_dir() {
                self.collect(base, &path, out)?;
                continue;
            }
            if !metadata.is_file() {
                continue;
            }
            let relative = path
                .strip_prefix(base)
                .map_err(|_| io::Error::new(io::ErrorKind::InvalidData, "path escapes subtree"))?;
            let relative = relative.to_string_lossy().replace('\\', "/");
            if self.is_hidden(&relative) {
                continue;
            }
            out.push(relative);
        }
        Ok(())
    }

    fn check_regular_file(&self, path: &Path) -> io::Result<()> {
        let metadata = fs::symlink_metadata(path)?;
        if metadata.file_type().is_symlink()
            || !metadata.is_file()
            || link_count(path, &metadata)? > 1
        {
            return Err(invalid_data("target is not a subtree-regular file"));
        }
        Ok(())
    }

    fn resolve(&self, relative: &str, create_parents: bool) -> io::Result<PathBuf> {
        let candidate = Path::new(relative);
        if candidate.as_os_str().is_empty() || candidate.is_absolute() {
            return Err(invalid_path());
        }
        let mut parts = Vec::new();
        for component in candidate.components() {
            match component {
                Component::Normal(part) => {
                    let text = part.to_string_lossy();
                    // 点段默认拒；kernel 密文名（`.env` 等）例外——见 `acl::is_secret_path`。
                    let secret_seg = crate::acl::is_secret_path(text.as_ref());
                    if (text.starts_with('.') && !secret_seg)
                        || text.contains('\\')
                        || text.contains('/')
                        || text.contains(':')
                        || text.ends_with('.')
                        || text.ends_with(' ')
                        || is_reserved_name(&text)
                    {
                        return Err(invalid_path());
                    }
                    parts.push(part.to_os_string());
                }
                _ => return Err(invalid_path()),
            }
        }
        if parts.is_empty() {
            return Err(invalid_path());
        }
        let mut current = self.root.clone();
        for part in &parts[..parts.len() - 1] {
            let next = current.join(part);
            match fs::symlink_metadata(&next) {
                Ok(metadata) => {
                    if metadata.file_type().is_symlink() || !metadata.is_dir() {
                        return Err(invalid_path());
                    }
                }
                Err(error) if error.kind() == io::ErrorKind::NotFound => {
                    if !create_parents {
                        return Err(error);
                    }
                    fs::create_dir(&next)?;
                }
                Err(error) => return Err(error),
            }
            current = next;
        }
        // 只解析一次父路径（不是每层一次）：任何一层是符号链接/联接，最终目标
        // 都会落到 root 之外，这里一次就看得出来。省掉的 N-1 次 canonicalize
        // 是每条指令都在付的固定开销。
        let resolved = fs::canonicalize(&current)?;
        if !resolved.starts_with(&self.root) {
            return Err(io::Error::new(
                io::ErrorKind::PermissionDenied,
                "path escapes subtree",
            ));
        }
        Ok(resolved.join(parts.last().expect("parts is not empty")))
    }
}

fn is_reserved_name(name: &str) -> bool {
    let upper = name.to_ascii_uppercase();
    let stem = upper.split('.').next().unwrap_or("");
    if matches!(stem, "CON" | "PRN" | "AUX" | "NUL") {
        return true;
    }
    let bytes = stem.as_bytes();
    bytes.len() == 4
        && (stem.starts_with("COM") || stem.starts_with("LPT"))
        && bytes[3].is_ascii_digit()
        && bytes[3] != b'0'
}

#[cfg(windows)]
fn link_count(path: &Path, _metadata: &fs::Metadata) -> io::Result<u64> {
    win::link_count(path)
}

#[cfg(unix)]
fn link_count(_path: &Path, metadata: &fs::Metadata) -> io::Result<u64> {
    use std::os::unix::fs::MetadataExt;
    Ok(metadata.nlink())
}

#[cfg(not(any(windows, unix)))]
fn link_count(_path: &Path, _metadata: &fs::Metadata) -> io::Result<u64> {
    Ok(1)
}

#[cfg(windows)]
mod win {
    use std::ffi::c_void;
    use std::io;
    use std::os::windows::ffi::OsStrExt;
    use std::path::Path;

    #[repr(C)]
    struct Filetime {
        low: u32,
        high: u32,
    }

    #[repr(C)]
    struct ByHandleFileInformation {
        attributes: u32,
        creation_time: Filetime,
        last_access_time: Filetime,
        last_write_time: Filetime,
        volume_serial_number: u32,
        file_size_high: u32,
        file_size_low: u32,
        number_of_links: u32,
        file_index_high: u32,
        file_index_low: u32,
    }

    #[link(name = "kernel32")]
    extern "system" {
        fn CreateFileW(
            name: *const u16,
            desired_access: u32,
            share_mode: u32,
            security_attributes: *mut c_void,
            creation_disposition: u32,
            flags_and_attributes: u32,
            template_file: *mut c_void,
        ) -> *mut c_void;
        fn GetFileInformationByHandle(
            handle: *mut c_void,
            information: *mut ByHandleFileInformation,
        ) -> i32;
        fn CloseHandle(handle: *mut c_void) -> i32;
    }

    pub fn link_count(path: &Path) -> io::Result<u64> {
        let wide: Vec<u16> = path
            .as_os_str()
            .encode_wide()
            .chain(std::iter::once(0))
            .collect();
        let handle = unsafe {
            CreateFileW(
                wide.as_ptr(),
                0,
                1 | 2 | 4,
                std::ptr::null_mut(),
                3,
                0x0200_0000,
                std::ptr::null_mut(),
            )
        };
        if handle.is_null() || handle as isize == -1 {
            return Err(io::Error::last_os_error());
        }
        let mut information: ByHandleFileInformation = unsafe { std::mem::zeroed() };
        let ok = unsafe { GetFileInformationByHandle(handle, &mut information) };
        let error = io::Error::last_os_error();
        unsafe { CloseHandle(handle) };
        if ok == 0 {
            return Err(error);
        }
        Ok(information.number_of_links as u64)
    }
}

fn invalid_path() -> io::Error {
    io::Error::new(io::ErrorKind::InvalidInput, "invalid subtree path")
}

fn invalid_data(message: &'static str) -> io::Error {
    io::Error::new(io::ErrorKind::InvalidData, message)
}

fn not_found(message: &'static str) -> io::Error {
    io::Error::new(io::ErrorKind::NotFound, message)
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::sync::atomic::{AtomicU64, Ordering};
    use std::time::{SystemTime, UNIX_EPOCH};

    static NEXT: AtomicU64 = AtomicU64::new(0);

    fn temp_dir() -> PathBuf {
        let nanos = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .unwrap()
            .as_nanos();
        let seq = NEXT.fetch_add(1, Ordering::Relaxed);
        let path = std::env::temp_dir().join(format!(
            "reassay-fs-{}-{}-{}",
            std::process::id(),
            nanos,
            seq
        ));
        fs::create_dir_all(&path).unwrap();
        path
    }

    #[test]
    fn read_write_round_trip() {
        let dir = temp_dir();
        let workspace = FsWorkspace::open(&dir).unwrap();
        workspace.write("a/b.txt", "hello").unwrap();
        assert_eq!(workspace.read("a/b.txt").unwrap(), "hello");
        assert_eq!(workspace.list().unwrap(), vec!["a/b.txt".to_string()]);
        fs::remove_dir_all(dir).unwrap();
    }

    #[test]
    fn rejects_parent_and_hidden_paths() {
        let dir = temp_dir();
        let workspace = FsWorkspace::open(&dir).unwrap();
        assert!(workspace.write("../escape.txt", "x").is_err());
        assert!(workspace.write(".hidden", "x").is_err());
        fs::remove_dir_all(dir).unwrap();
    }

    #[test]
    fn rejects_windows_reserved_and_stream_names() {
        let dir = temp_dir();
        let workspace = FsWorkspace::open(&dir).unwrap();
        for name in [
            "CON",
            "con.txt",
            "COM1.log",
            "LPT9",
            "NUL",
            "aux:stream",
            "tail.",
            "tail ",
        ] {
            assert!(
                workspace.write(name, "x").is_err(),
                "{name} must be rejected"
            );
        }
        fs::remove_dir_all(dir).unwrap();
    }

    #[test]
    fn read_does_not_create_missing_parents() {
        let dir = temp_dir();
        let workspace = FsWorkspace::open(&dir).unwrap();
        assert!(!workspace.exists_file("missing/deep.txt").unwrap());
        assert!(workspace.read("missing/deep.txt").is_err());
        assert!(!dir.join("missing").exists());
        fs::remove_dir_all(dir).unwrap();
    }

    #[test]
    fn remove_restores_absent_file() {
        let dir = temp_dir();
        let workspace = FsWorkspace::open(&dir).unwrap();
        workspace.write_bytes("a.bin", &[0, 1, 255]).unwrap();
        assert_eq!(workspace.read_bytes("a.bin").unwrap(), vec![0, 1, 255]);
        workspace.remove("a.bin").unwrap();
        assert!(!workspace.exists_file("a.bin").unwrap());
        fs::remove_dir_all(dir).unwrap();
    }

    #[test]
    fn snapshot_is_the_whole_visible_world() {
        let dir = temp_dir();
        let workspace = FsWorkspace::open(&dir).unwrap();
        workspace.write_bytes("z.bin", &[1, 2]).unwrap();
        workspace.write("a/b.txt", "hello").unwrap();
        let world = workspace.snapshot().unwrap();
        assert_eq!(world.len(), 2);
        assert_eq!(world.get("z.bin"), Some(&vec![1, 2]));
        assert_eq!(world.get("a/b.txt"), Some(&b"hello".to_vec()));
        fs::remove_dir_all(dir).unwrap();
    }

    #[cfg(windows)]
    #[test]
    fn rejects_hard_links_that_escape_the_subtree() {
        let dir = temp_dir();
        let name = dir.file_name().unwrap().to_string_lossy().to_string();
        let outside_dir = dir.with_file_name(format!("{name}-outside"));
        fs::create_dir_all(&outside_dir).unwrap();
        let outside = outside_dir.join("outside.bin");
        fs::write(&outside, b"outside").unwrap();
        let workspace = FsWorkspace::open(&dir).unwrap();
        if fs::hard_link(&outside, dir.join("linked.bin")).is_err() {
            fs::remove_dir_all(&outside_dir).unwrap();
            fs::remove_dir_all(&dir).unwrap();
            return;
        }
        assert!(workspace.write("linked.bin", "x").is_err());
        assert!(workspace.read("linked.bin").is_err());
        assert!(workspace.remove("linked.bin").is_err());
        fs::remove_dir_all(&outside_dir).unwrap();
        fs::remove_dir_all(&dir).unwrap();
    }
}
