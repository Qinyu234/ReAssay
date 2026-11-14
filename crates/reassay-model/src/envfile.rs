//! 从 `.env` 装载 KEY（不依赖 dotenv crate）。已存在的环境变量优先，不覆盖。

use std::env;
use std::fs;
use std::io;
use std::path::Path;

pub fn load_dotenv() -> io::Result<()> {
    for candidate in [".env", "crates/reassay-model/.env"] {
        let path = Path::new(candidate);
        if path.is_file() {
            load_path(path)?;
            return Ok(());
        }
    }
    Ok(())
}

fn load_path(path: &Path) -> io::Result<()> {
    let text = fs::read_to_string(path)?;
    for raw in text.lines() {
        let line = raw.trim();
        if line.is_empty() || line.starts_with('#') {
            continue;
        }
        let Some((key, value)) = line.split_once('=') else {
            continue;
        };
        let key = key.trim();
        if key.is_empty() || env::var_os(key).is_some() {
            continue;
        }
        let value = strip_quotes(value.trim());
        env::set_var(key, value);
    }
    Ok(())
}

fn strip_quotes(value: &str) -> &str {
    if value.len() >= 2 {
        let bytes = value.as_bytes();
        if (bytes[0] == b'"' && bytes[value.len() - 1] == b'"')
            || (bytes[0] == b'\'' && bytes[value.len() - 1] == b'\'')
        {
            return &value[1..value.len() - 1];
        }
    }
    value
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::sync::atomic::{AtomicU64, Ordering};
    use std::time::{SystemTime, UNIX_EPOCH};

    #[test]
    fn loads_missing_keys_only() {
        let nanos = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .unwrap()
            .as_nanos();
        let seq = AtomicU64::new(0).fetch_add(1, Ordering::Relaxed);
        let dir = env::temp_dir().join(format!(
            "reassay-env-{}-{}",
            std::process::id(),
            nanos + seq as u128
        ));
        fs::create_dir_all(&dir).unwrap();
        let path = dir.join("t.env");
        fs::write(
            &path,
            "REASSAY_ENV_TEST_A=one\n# c\nREASSAY_ENV_TEST_B=\"two\"\n",
        )
        .unwrap();
        env::remove_var("REASSAY_ENV_TEST_A");
        env::set_var("REASSAY_ENV_TEST_B", "keep");
        load_path(&path).unwrap();
        assert_eq!(env::var("REASSAY_ENV_TEST_A").unwrap(), "one");
        assert_eq!(env::var("REASSAY_ENV_TEST_B").unwrap(), "keep");
        env::remove_var("REASSAY_ENV_TEST_A");
        env::remove_var("REASSAY_ENV_TEST_B");
        fs::remove_dir_all(dir).unwrap();
    }
}
