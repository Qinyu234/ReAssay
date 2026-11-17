//! 超薄 C ABI 协作面（BUILD）：**只用 Rust `extern "C"`**，不入库 `.c`／`.cpp`。
//! 多语言侧经 C ABI 调这些符号；实现与真相仍在 Rust／链上。

use std::ffi::CStr;
use std::os::raw::{c_char, c_int, c_ulonglong};

/// ABI 版本：破坏性变更才跳主版本。
pub const ABI_VERSION: u32 = 1;

/// 返回 ABI 主版本（C：`uint32_t reassay_abi_version(void)`）。
#[no_mangle]
pub extern "C" fn reassay_abi_version() -> u32 {
    ABI_VERSION
}

/// 对 UTF-8 字节做 FNV-1a 64，供跨语言握手校验同一载荷。
/// `ptr`/`len` 无效或非 UTF-8 → 返回 0。
#[no_mangle]
pub unsafe extern "C" fn reassay_abi_fnv1a64(ptr: *const u8, len: usize) -> c_ulonglong {
    if ptr.is_null() && len > 0 {
        return 0;
    }
    let bytes = if len == 0 {
        &[][..]
    } else {
        std::slice::from_raw_parts(ptr, len)
    };
    if std::str::from_utf8(bytes).is_err() {
        return 0;
    }
    fnv1a64(bytes)
}

/// C 字符串便捷入口：`reassay_abi_fnv1a64_cstr("hello")`。
#[no_mangle]
pub unsafe extern "C" fn reassay_abi_fnv1a64_cstr(s: *const c_char) -> c_ulonglong {
    if s.is_null() {
        return 0;
    }
    let c = CStr::from_ptr(s);
    match c.to_str() {
        Ok(text) => fnv1a64(text.as_bytes()),
        Err(_) => 0,
    }
}

/// 健康检查：恒返回 0。
#[no_mangle]
pub extern "C" fn reassay_abi_ping() -> c_int {
    0
}

fn fnv1a64(bytes: &[u8]) -> u64 {
    let mut hash: u64 = 0xcbf29ce484222325;
    for b in bytes {
        hash ^= u64::from(*b);
        hash = hash.wrapping_mul(0x100000001b3);
    }
    hash
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::ffi::CString;

    #[test]
    fn green_abi_version_and_ping() {
        assert_eq!(reassay_abi_version(), 1);
        assert_eq!(reassay_abi_ping(), 0);
    }

    #[test]
    fn green_fnv_stable() {
        let s = b"hello";
        let a = unsafe { reassay_abi_fnv1a64(s.as_ptr(), s.len()) };
        let c = CString::new("hello").unwrap();
        let b = unsafe { reassay_abi_fnv1a64_cstr(c.as_ptr()) };
        assert_eq!(a, b);
        assert_ne!(a, 0);
    }

    #[test]
    fn red_repo_has_no_cpp_sources() {
        // 禁令回归：最小工作情景不得引入 cpp。
        let root = std::path::Path::new(env!("CARGO_MANIFEST_DIR"));
        for entry in walkdir_rs(root) {
            let path = entry;
            let name = path.file_name().and_then(|s| s.to_str()).unwrap_or("");
            let ext = path.extension().and_then(|s| s.to_str()).unwrap_or("");
            assert!(
                ext != "cpp" && ext != "cxx" && ext != "cc" && name != "CMakeLists.txt",
                "forbidden C++/cmake path: {}",
                path.display()
            );
        }
    }

    fn walkdir_rs(root: &std::path::Path) -> Vec<std::path::PathBuf> {
        let mut out = Vec::new();
        let mut stack = vec![root.to_path_buf()];
        while let Some(dir) = stack.pop() {
            let Ok(rd) = std::fs::read_dir(&dir) else {
                continue;
            };
            for ent in rd.flatten() {
                let p = ent.path();
                let name = p.file_name().and_then(|s| s.to_str()).unwrap_or("");
                // research/* 是 gitignore 的外部参考，不是本项目源码；
                // 其余点目录也是本机运行期状态，不纳入「仓库不得有 cpp」的判定。
                if name.starts_with('.')
                    || name == "target"
                    || name == "research"
                    || name == "node_modules"
                {
                    continue;
                }
                if p.is_dir() {
                    stack.push(p);
                } else {
                    out.push(p);
                }
            }
        }
        out
    }
}
