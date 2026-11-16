//! `start URL`：把 URL 交给宿主的默认浏览器。
//!
//! 界面是**外部**（[`docs/06-tools.md`](../../docs/06-tools.md)）：它不写世界，只落一条
//! `external` 事件——目标、时刻由事件流记，内容在浏览器里，不在模型里。
//!
//! 动词不造新词：Windows 的 shell 内建就是 `start`，Linux 是 `xdg-open`，macOS 是
//! `open`。本机只有 Windows 那一条被实现，另两个在对应平台上同名实现。
//!
//! 为什么不是"打开一个目录/文件"：那会让 `start` 变成任意进程启动器。这里只收
//! http/https，且 URL 里不许出现 shell 元字符——`cmd /c start` 会把参数重新拼成
//! 一条命令行，拼进去的 `&` 就是一条新命令。
//!
//! 批准按**目标**分，不按 URL 形式分：指向回环（`localhost`、`127/8`、`[::1]`）是
//! 本地开发，只要 `Exec`；指向外部主机就是一次出站，和 `curl` 同一类，要 `Net`。

use std::io;

/// URL 里不许出现的字符：`cmd` 的元字符、引号、空白、控制字符。
/// 这条限制是给 Windows 的 `start` 用的；换到别的平台也同样收紧，别为平台差异开口子。
const FORBIDDEN: &[char] = &[
    '&', '|', '<', '>', '^', '"', '\'', '`', '\n', '\r', '\t', ' ', '%', '!',
];

/// `start URL` 的准入：恰好一个 http/https URL，且不含 shell 元字符。
pub fn classify_start(args: &[String]) -> io::Result<String> {
    let [url] = args else {
        return Err(reject("start needs exactly one URL"));
    };
    if !(url.starts_with("http://") || url.starts_with("https://")) {
        return Err(reject(
            "start only takes http/https URLs; it is not a file opener",
        ));
    }
    if let Some(bad) = url.chars().find(|ch| FORBIDDEN.contains(ch)) {
        return Err(reject(&format!(
            "start refuses URLs containing {bad:?}: the shell would re-split the command line"
        )));
    }
    Ok(url.clone())
}

/// 这条 `start` 要不要先授予 `Net`。不是「许不许开」，而是「这次开会不会出站」。
///
/// 本地开发就是起个 dev server 再开 `localhost`：那条路不该被网络授权挡住。反过来，
/// 外部主机哪怕只是让人看一眼，机器也真的发了 DNS 与请求，和其他出站同一道门。
/// 保守的方向是**判不出来就当外部**：`user@host` 一律算外部，省得靠猜谁是主机。
pub fn needs_network_start(url: &str) -> bool {
    !is_loopback(url)
}

/// URL 指向本机吗：`localhost`、`127.0.0.0/8`、`[::1]`。
///
/// 这里只做够用的一层字符串切分，不引 URL 解析库（根 crate 零依赖）：去掉 scheme、
/// 取 authority、去掉 port，再认三种回环写法。
fn is_loopback(url: &str) -> bool {
    let rest = url
        .strip_prefix("http://")
        .or_else(|| url.strip_prefix("https://"));
    let Some(rest) = rest else {
        return false;
    };
    let authority = rest.split(['/', '?', '#']).next().unwrap_or("");
    // 用户信息段一律当外部：`https://localhost@evil.test` 的主机是 evil.test。
    if authority.contains('@') {
        return false;
    }
    let host = if let Some(after_bracket) = authority.strip_prefix('[') {
        // IPv6 字面量：`[::1]:5173`
        after_bracket.split(']').next().unwrap_or("")
    } else {
        authority.split(':').next().unwrap_or("")
    };
    if host.eq_ignore_ascii_case("localhost") {
        return true;
    }
    if let Some(tail) = host.strip_prefix("127.") {
        // 整个 127/8 都是回环；四段十进制才认，别把 `127.0.0.1.evil.test` 算进来。
        let parts: Vec<&str> = tail.split('.').collect();
        return parts.len() == 3 && parts.iter().all(|part| part.parse::<u8>().is_ok());
    }
    host == "::1"
}

/// 交给默认浏览器。**没有返回值语义**：浏览器开起来了就算成功，页面加载成功与否
/// 不在这条命令的观测范围内（那是浏览器的事，也只记事件）。
pub fn run_start(url: &str) -> io::Result<()> {
    let mut command = launcher();
    let status = command
        .args(["", url])
        .status()
        .map_err(|error| io::Error::new(error.kind(), format!("cannot start browser: {error}")))?;
    if !status.success() {
        return Err(io::Error::new(
            io::ErrorKind::Other,
            format!("browser launcher exited with {status}"),
        ));
    }
    Ok(())
}

#[cfg(windows)]
fn launcher() -> std::process::Command {
    // `start` 是 cmd 的内建，不是可执行文件；第一个带引号的参数会被当成窗口标题，
    // 所以先给一个空标题，URL 才是它要打开的东西。
    let mut command = std::process::Command::new("cmd");
    command.args(["/c", "start"]);
    command
}

#[cfg(target_os = "macos")]
fn launcher() -> std::process::Command {
    std::process::Command::new("open")
}

#[cfg(all(unix, not(target_os = "macos")))]
fn launcher() -> std::process::Command {
    std::process::Command::new("xdg-open")
}

fn reject(message: &str) -> io::Error {
    io::Error::new(io::ErrorKind::InvalidInput, message.to_string())
}

#[cfg(test)]
mod browser_tests {
    use super::*;

    fn args(words: &[&str]) -> Vec<String> {
        words.iter().map(|word| word.to_string()).collect()
    }

    #[test]
    fn green_http_urls_are_admitted() {
        for url in ["https://example.com", "http://127.0.0.1:8080/a"] {
            assert_eq!(classify_start(&args(&[url])).unwrap(), url);
        }
    }

    #[test]
    fn red_non_http_and_metacharacters_are_refused() {
        // `start` 不是文件打开器，也不是命令启动器。
        for url in ["file:///C:/Windows", "javascript:alert(1)", "calc.exe", ""] {
            assert!(classify_start(&args(&[url])).is_err(), "{url:?}");
        }
        // 拼进命令行的元字符一律拒：`&` 在 cmd 里就是分号。
        for url in [
            "https://a.test/?x=1&y=2",
            "https://a.test/|calc",
            "https://a.test/^x",
            "https://a.test/\"x\"",
            "https://a.test/a b",
        ] {
            let error = classify_start(&args(&[url])).unwrap_err();
            assert!(
                error.to_string().contains("re-split") || error.to_string().contains("http"),
                "{url:?}: {error}"
            );
        }
    }

    #[test]
    fn red_arity_is_exact() {
        assert!(classify_start(&[]).is_err());
        assert!(classify_start(&args(&["https://a.test", "https://b.test"])).is_err());
    }

    #[test]
    fn green_loopback_targets_are_local() {
        // 本地开发那条路：dev server 在本机，不该要网络授权。
        for url in [
            "http://localhost",
            "http://localhost:5173/",
            "http://localhost:5173/index.html?x=1#top",
            "http://LOCALHOST:3000",
            "http://127.0.0.1:8080",
            "http://127.0.0.53",
            "http://[::1]:5173/",
        ] {
            assert!(
                !needs_network_start(url),
                "{url} is a loopback target and must not need Net"
            );
        }
    }

    #[test]
    fn red_outside_targets_are_outbound() {
        // 判不出来就当外部：宁可多要一次授权，也不让出站从边角漏过去。
        for url in [
            "https://example.com",
            "https://example.com/localhost",
            "https://localhost.evil.test",
            "https://localhost@evil.test",
            "https://[::1]@evil.test/",
            "http://127.0.0.1.evil.test",
            "http://0.0.0.0:5173",
            "http://127.1",
            "file:///C:/Windows",
        ] {
            assert!(
                needs_network_start(url),
                "{url} is not loopback and must need Net"
            );
        }
    }
}
