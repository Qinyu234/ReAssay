//! 内容寻址对象库：`objects/blobs/<aa>/<digest>` + `objects/links/<path>` → digest。
//! 取代按路径命名的回退落点；供删除回退与对象库检索共用。

use crate::sha256;
use std::fs;
use std::io;
use std::path::{Path, PathBuf};

/// `<state>/objects` 根。
pub struct ObjectStore {
    root: PathBuf,
}

impl ObjectStore {
    pub fn open(state_root: impl AsRef<Path>) -> Self {
        Self {
            root: state_root.as_ref().join("objects"),
        }
    }

    pub fn root(&self) -> &Path {
        &self.root
    }

    /// 写入字节；已存在则复用。返回 64 位 hex digest。
    pub fn put(&self, bytes: &[u8]) -> io::Result<String> {
        let digest = sha256::hex(bytes);
        let path = self.blob_path(&digest);
        if path.is_file() {
            return Ok(digest);
        }
        if let Some(parent) = path.parent() {
            fs::create_dir_all(parent)?;
        }
        let tmp = path.with_extension("tmp");
        fs::write(&tmp, bytes)?;
        fs::rename(&tmp, &path)?;
        Ok(digest)
    }

    pub fn get(&self, digest: &str) -> io::Result<Option<Vec<u8>>> {
        if !is_digest(digest) {
            return Ok(None);
        }
        match fs::read(self.blob_path(digest)) {
            Ok(bytes) => Ok(Some(bytes)),
            Err(error) if error.kind() == io::ErrorKind::NotFound => Ok(None),
            Err(error) => Err(error),
        }
    }

    /// 路径 → digest；旧绑定的 refcount 下降。
    pub fn bind(&self, relative: &str, digest: &str) -> io::Result<()> {
        if !is_digest(digest) {
            return Err(io::Error::new(
                io::ErrorKind::InvalidInput,
                "object digest must be 64 hex chars",
            ));
        }
        fs::create_dir_all(self.links_dir())?;
        let link = self.link_path(relative);
        if let Ok(old) = fs::read_to_string(&link) {
            let old = old.trim();
            if old == digest {
                return Ok(());
            }
            if is_digest(old) {
                self.decref(old)?;
            }
        }
        fs::write(&link, digest)?;
        self.incref(digest)?;
        Ok(())
    }

    pub fn unbind(&self, relative: &str) -> io::Result<()> {
        let link = self.link_path(relative);
        let digest = match fs::read_to_string(&link) {
            Ok(text) => text,
            Err(error) if error.kind() == io::ErrorKind::NotFound => return Ok(()),
            Err(error) => return Err(error),
        };
        let _ = fs::remove_file(&link);
        let digest = digest.trim();
        if is_digest(digest) {
            self.decref(digest)?;
        }
        Ok(())
    }

    pub fn digest_for(&self, relative: &str) -> io::Result<Option<String>> {
        match fs::read_to_string(self.link_path(relative)) {
            Ok(text) => {
                let digest = text.trim().to_string();
                if is_digest(&digest) {
                    Ok(Some(digest))
                } else {
                    Ok(None)
                }
            }
            Err(error) if error.kind() == io::ErrorKind::NotFound => Ok(None),
            Err(error) => Err(error),
        }
    }

    pub fn put_and_bind(&self, relative: &str, bytes: &[u8]) -> io::Result<String> {
        let digest = self.put(bytes)?;
        self.bind(relative, &digest)?;
        Ok(digest)
    }

    pub fn recall_path(&self, relative: &str) -> io::Result<Option<Vec<u8>>> {
        match self.digest_for(relative)? {
            Some(digest) => self.get(&digest),
            None => Ok(None),
        }
    }

    /// 列出全部 blob digest（用于对象库检索）。
    pub fn list_digests(&self) -> io::Result<Vec<String>> {
        let blobs = self.root.join("blobs");
        if !blobs.is_dir() {
            return Ok(Vec::new());
        }
        let mut out = Vec::new();
        for fan in fs::read_dir(&blobs)? {
            let fan = fan?;
            if !fan.file_type()?.is_dir() {
                continue;
            }
            let prefix = fan.file_name().to_string_lossy().into_owned();
            for entry in fs::read_dir(fan.path())? {
                let entry = entry?;
                if !entry.file_type()?.is_file() {
                    continue;
                }
                let name = entry.file_name().to_string_lossy().into_owned();
                let digest = format!("{prefix}{name}");
                if is_digest(&digest) {
                    out.push(digest);
                }
            }
        }
        out.sort();
        Ok(out)
    }

    /// 路径绑定表：`(path, digest)`。
    pub fn list_links(&self) -> io::Result<Vec<(String, String)>> {
        let dir = self.links_dir();
        if !dir.is_dir() {
            return Ok(Vec::new());
        }
        let mut out = Vec::new();
        for entry in fs::read_dir(dir)? {
            let entry = entry?;
            if !entry.file_type()?.is_file() {
                continue;
            }
            let encoded = entry.file_name().to_string_lossy().into_owned();
            let path = decode_path(&encoded);
            if let Ok(digest) = fs::read_to_string(entry.path()) {
                let digest = digest.trim().to_string();
                if is_digest(&digest) {
                    out.push((path, digest));
                }
            }
        }
        out.sort_by(|a, b| a.0.cmp(&b.0));
        Ok(out)
    }

    fn blob_path(&self, digest: &str) -> PathBuf {
        self.root
            .join("blobs")
            .join(&digest[..2])
            .join(&digest[2..])
    }

    fn links_dir(&self) -> PathBuf {
        self.root.join("links")
    }

    fn link_path(&self, relative: &str) -> PathBuf {
        self.links_dir().join(encode_path(relative))
    }

    fn rc_path(&self, digest: &str) -> PathBuf {
        self.root.join("rc").join(digest)
    }

    fn incref(&self, digest: &str) -> io::Result<()> {
        let path = self.rc_path(digest);
        if let Some(parent) = path.parent() {
            fs::create_dir_all(parent)?;
        }
        let next = match fs::read_to_string(&path) {
            Ok(text) => text.trim().parse::<u64>().unwrap_or(0).saturating_add(1),
            Err(error) if error.kind() == io::ErrorKind::NotFound => 1,
            Err(error) => return Err(error),
        };
        fs::write(path, next.to_string())
    }

    fn decref(&self, digest: &str) -> io::Result<()> {
        let path = self.rc_path(digest);
        let next = match fs::read_to_string(&path) {
            Ok(text) => text.trim().parse::<u64>().unwrap_or(0).saturating_sub(1),
            Err(error) if error.kind() == io::ErrorKind::NotFound => 0,
            Err(error) => return Err(error),
        };
        if next == 0 {
            let _ = fs::remove_file(&path);
            let blob = self.blob_path(digest);
            match fs::remove_file(&blob) {
                Ok(()) => Ok(()),
                Err(error) if error.kind() == io::ErrorKind::NotFound => Ok(()),
                Err(error) => Err(error),
            }
        } else {
            fs::write(path, next.to_string())
        }
    }
}

fn is_digest(text: &str) -> bool {
    text.len() == 64 && text.bytes().all(|b| b.is_ascii_hexdigit())
}

fn encode_path(relative: &str) -> String {
    relative.replace('/', "__").replace('\\', "__")
}

fn decode_path(encoded: &str) -> String {
    encoded.replace("__", "/")
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::time::{SystemTime, UNIX_EPOCH};

    fn tmp() -> PathBuf {
        let nanos = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .unwrap()
            .as_nanos();
        let dir = std::env::temp_dir().join(format!("reassay-objects-{nanos}"));
        fs::create_dir_all(&dir).unwrap();
        dir
    }

    #[test]
    fn green_same_bytes_share_one_blob() {
        let root = tmp();
        let store = ObjectStore::open(&root);
        let a = store.put_and_bind("a.txt", b"same").unwrap();
        let b = store.put_and_bind("b.txt", b"same").unwrap();
        assert_eq!(a, b);
        assert_eq!(store.list_digests().unwrap().len(), 1);
        store.unbind("a.txt").unwrap();
        assert!(store.get(&a).unwrap().is_some());
        store.unbind("b.txt").unwrap();
        assert!(store.get(&a).unwrap().is_none());
        let _ = fs::remove_dir_all(root);
    }
}
