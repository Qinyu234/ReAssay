#![cfg_attr(not(debug_assertions), windows_subsystem = "windows")]

//! 极薄的桌面壳：**不承载语义，只负责把本地 HTTP 页面装进窗口。**
//!
//! 启动顺序：
//! 1. 找到仓库根（`REASSAY_ROOT` 或向上找 `pyproject.toml`）；
//! 2. 用 `uv run python -m reassay.kernel` 拉起本地服务；
//! 3. 等 `<state>/server.json` 出现，把窗口导航到它；
//! 4. 退出时杀掉子进程。
//!
//! 前端仍是 `web/dist`，内核仍是同一个 `KernelServer`；桌面壳不复制任何语义。

use std::{
    env, fs,
    path::{Path, PathBuf},
    process::{Child, Command, Stdio},
    sync::{Arc, Mutex},
    thread,
    time::{Duration, Instant},
};

use tauri::{AppHandle, Manager, RunEvent};

#[cfg(windows)]
mod single_instance {
    //! 一个用户只允许一个桌面壳：第二个实例把已有窗口提到前台后立刻退出。
    //!
    //! 用命名 mutex 而不是 PID 文件：进程崩溃时内核自动释放，不会留下假锁。
    //! 句柄故意不关闭，活到进程结束。

    use std::ffi::OsStr;
    use std::os::windows::ffi::OsStrExt;
    use std::ptr::null;

    #[link(name = "kernel32")]
    extern "system" {
        fn CreateMutexW(
            attributes: *const core::ffi::c_void,
            owner: i32,
            name: *const u16,
        ) -> isize;
        fn GetLastError() -> u32;
        fn SetLastError(value: u32);
    }

    #[link(name = "user32")]
    extern "system" {
        fn FindWindowW(class: *const u16, window: *const u16) -> isize;
        fn ShowWindow(window: isize, command: i32) -> i32;
        fn SetForegroundWindow(window: isize) -> i32;
    }

    const ERROR_ALREADY_EXISTS: u32 = 183;
    const SW_RESTORE: i32 = 9;

    fn wide(text: &str) -> Vec<u16> {
        OsStr::new(text).encode_wide().chain(Some(0)).collect()
    }

    /// 返回 true 表示已有实例，调用方应直接退出。
    pub fn claim_or_focus(title: &str, mutex_name: &str) -> bool {
        let name = wide(mutex_name);
        unsafe {
            SetLastError(0);
            let handle = CreateMutexW(null(), 0, name.as_ptr());
            if handle == 0 {
                // 锁本身不可用时不阻塞启动；宁可多开，也不要打不开。
                return false;
            }
            if GetLastError() != ERROR_ALREADY_EXISTS {
                return false;
            }
            let window_title = wide(title);
            let window = FindWindowW(null(), window_title.as_ptr());
            if window != 0 {
                ShowWindow(window, SW_RESTORE);
                SetForegroundWindow(window);
            }
            true
        }
    }
}

struct ServerState(Arc<Mutex<Option<(Child, PathBuf)>>>);

fn main() {
    #[cfg(windows)]
    if single_instance::claim_or_focus("Reassay", r"Local\Reassay.Desktop") {
        return;
    }

    let app = tauri::Builder::default()
        .setup(|app| {
            let state = Arc::new(Mutex::new(None));
            app.manage(ServerState(state.clone()));
            if let Some(window) = app.get_webview_window("main") {
                let exit_state = state.clone();
                window.on_window_event(move |event| {
                    if matches!(event, tauri::WindowEvent::Destroyed) {
                        stop_server(&exit_state);
                    }
                });
            }
            let handle = app.handle().clone();
            thread::spawn(move || {
                if let Err(error) = start_and_navigate(&handle, &state) {
                    show_error(&handle, &error);
                }
            });
            Ok(())
        })
        .build(tauri::generate_context!())
        .expect("failed to build Reassay");

    app.run(|app_handle, event| {
        if matches!(event, RunEvent::Exit | RunEvent::ExitRequested { .. }) {
            if let Some(state) = app_handle.try_state::<ServerState>() {
                stop_server(&state.0);
            }
        }
    });
}

fn start_and_navigate(
    app: &AppHandle,
    state: &Arc<Mutex<Option<(Child, PathBuf)>>>,
) -> Result<(), String> {
    let root = find_root()?;
    let state_dir = env::var("REASSAY_STATE")
        .map(PathBuf::from)
        .unwrap_or_else(|_| root.join(".reassay"));
    fs::create_dir_all(&state_dir).map_err(|error| {
        format!("无法创建状态目录 {}：{error}", state_dir.display())
    })?;

    let discovery = state_dir.join("server.json");
    // 上一次异常退出可能留下指向死端口的 server.json；先删掉再等新的。
    let _ = fs::remove_file(&discovery);

    let paths = env::var("REASSAY_PATHS").unwrap_or_else(|_| "docs".to_string());
    let log_path = state_dir.join("desktop-server.log");
    let log = fs::File::create(&log_path)
        .map_err(|error| format!("无法写 {}：{error}", log_path.display()))?;
    let log_err = log
        .try_clone()
        .map_err(|error| format!("无法复制日志句柄：{error}"))?;

    let mut command = Command::new("uv");
    command
        .args([
            "run",
            "python",
            "-m",
            // Use package __main__ (serve.main). Bare `-m reassay.kernel.server`
            // historically imported server.py and exited 0 with no CLI.
            "reassay.kernel",
            "--state",
        ])
        .arg(&state_dir)
        // Local desktop trial: seed human:web grants once if grants.jsonl missing.
        .arg("--bootstrap-grants")
        .current_dir(&root)
        .env("REASSAY_ROOT", &root)
        .stdout(Stdio::from(log))
        .stderr(Stdio::from(log_err));
    for path in paths.split(';').filter(|item| !item.trim().is_empty()) {
        command.args(["--paths", path.trim()]);
    }
    #[cfg(windows)]
    {
        use std::os::windows::process::CommandExt;
        command.creation_flags(0x0800_0000); // CREATE_NO_WINDOW
    }

    let child = command.spawn().map_err(|error| {
        format!(
            "无法启动 `uv run python -m reassay.kernel`：{error}\n\
             确认 uv 在 PATH 上，或设置 REASSAY_ROOT / REASSAY_STATE。日志：{}",
            log_path.display()
        )
    })?;
    if let Ok(mut guard) = state.lock() {
        *guard = Some((child, discovery.clone()));
    }

    let deadline = Instant::now() + Duration::from_secs(40);
    loop {
        if let Ok(mut guard) = state.lock() {
            if let Some((child, _)) = guard.as_mut() {
                if let Ok(Some(status)) = child.try_wait() {
                    return Err(format!(
                        "本地服务提前退出（{status}）。日志：{}",
                        log_path.display()
                    ));
                }
            }
        }
        if let Ok(text) = fs::read_to_string(&discovery) {
            if let Ok(value) = serde_json::from_str::<serde_json::Value>(&text) {
                if let Some(url) = value.get("url").and_then(|item| item.as_str()) {
                    if url.starts_with("http://127.0.0.1:") {
                        navigate(app, url);
                        return Ok(());
                    }
                }
            }
        }
        if Instant::now() > deadline {
            return Err(format!(
                "等待 server.json 超时。日志：{}",
                log_path.display()
            ));
        }
        thread::sleep(Duration::from_millis(150));
    }
}

fn navigate(app: &AppHandle, url: &str) {
    if let Some(window) = app.get_webview_window("main") {
        let quoted = serde_json::to_string(url).unwrap_or_else(|_| "\"\"".into());
        let _ = window.eval(&format!("window.location.replace({quoted});"));
    }
}

fn show_error(app: &AppHandle, message: &str) {
    if let Some(window) = app.get_webview_window("main") {
        let quoted =
            serde_json::to_string(message).unwrap_or_else(|_| "\"\"".into());
        let _ = window.eval(&format!("window.reassayError({quoted});"));
    }
    eprintln!("{message}");
}

fn find_root() -> Result<PathBuf, String> {
    if let Ok(value) = env::var("REASSAY_ROOT") {
        let path = PathBuf::from(value);
        if path.join("pyproject.toml").is_file() {
            return Ok(path);
        }
        return Err(format!(
            "REASSAY_ROOT={} 下没有 pyproject.toml",
            path.display()
        ));
    }
    // Staged beside the LocalAppData copy by build.ps1 (exe lives outside the repo).
    if let Ok(exe) = env::current_exe() {
        if let Some(parent) = exe.parent() {
            let marker = parent.join("reassay-root.txt");
            if let Ok(text) = fs::read_to_string(&marker) {
                let path = PathBuf::from(text.trim());
                if path.join("pyproject.toml").is_file() {
                    return Ok(path);
                }
            }
        }
    }
    if let Ok(cwd) = env::current_dir() {
        if let Some(found) = walk_up(&cwd) {
            return Ok(found);
        }
    }
    if let Ok(exe) = env::current_exe() {
        if let Some(found) = exe.parent().and_then(walk_up) {
            return Ok(found);
        }
    }
    Err("找不到 Reassay 仓库根；设置 REASSAY_ROOT 指向包含 pyproject.toml 的目录。".into())
}

fn walk_up(start: &Path) -> Option<PathBuf> {
    let mut current = start.to_path_buf();
    loop {
        if current.join("pyproject.toml").is_file() {
            return Some(current);
        }
        if !current.pop() {
            return None;
        }
    }
}

fn stop_server(state: &Arc<Mutex<Option<(Child, PathBuf)>>>) {
    let taken = match state.lock() {
        Ok(mut guard) => guard.take(),
        Err(_) => None,
    };
    if let Some((mut child, discovery)) = taken {
        #[cfg(windows)]
        {
            use std::os::windows::process::CommandExt;
            let _ = Command::new("taskkill")
                .args(["/PID", &child.id().to_string(), "/T", "/F"])
                .creation_flags(0x0800_0000)
                .status();
        }
        let _ = child.kill();
        let _ = child.wait();
        let _ = fs::remove_file(discovery);
    }
}
