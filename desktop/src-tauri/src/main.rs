//! ReAssay desktop shell — thin Tauri window over local UI (ADR-0035).
//! Default binary is a stub. Enable `--features tauri-shell` after Tauri 2 prereqs.
//!
//! D2: spawn `reassay-model ui` unless `REASSAY_UI_EXTERNAL=1`; kill on exit.

#![cfg_attr(all(not(debug_assertions), feature = "tauri-shell"), windows_subsystem = "windows")]

#[cfg(feature = "tauri-shell")]
mod shell {
    use std::io::{self, ErrorKind};
    use std::net::{TcpListener, TcpStream};
    use std::path::PathBuf;
    use std::process::{Child, Command};
    use std::sync::Mutex;
    use std::thread;
    use std::time::{Duration, Instant};
    use tauri::{Manager, RunEvent};

    static CHILD: Mutex<Option<Child>> = Mutex::new(None);
    #[cfg(windows)]
    static JOB: Mutex<Option<isize>> = Mutex::new(None);

    pub fn run() {
        let external = std::env::var("REASSAY_UI_EXTERNAL")
            .map(|v| v == "1" || v.eq_ignore_ascii_case("true"))
            .unwrap_or(false);

        let ui_url = match prepare_ui(external) {
            Ok(url) => url,
            Err(e) => {
                eprintln!("reassay-desktop: failed to start UI: {e}");
                std::process::exit(1);
            }
        };

        let url_for_setup = ui_url.clone();
        tauri::Builder::default()
            .setup(move |app| {
                if let Some(win) = app.get_webview_window("main") {
                    // Prefer navigate when available; eval fallback keeps us off fragile Url imports.
                    let js = format!(
                        "window.location.replace({})",
                        serde_json_str(&url_for_setup)
                    );
                    let _ = win.eval(&js);
                }
                Ok(())
            })
            .build(tauri::generate_context!())
            .expect("error while building reassay-desktop")
            .run(|_app, event| {
                if let RunEvent::Exit = event {
                    stop_child();
                }
            });
        stop_child();
    }

    fn serde_json_str(s: &str) -> String {
        let mut out = String::from('"');
        for c in s.chars() {
            match c {
                '\\' => out.push_str("\\\\"),
                '"' => out.push_str("\\\""),
                _ => out.push(c),
            }
        }
        out.push('"');
        out
    }

    fn prepare_ui(external: bool) -> io::Result<String> {
        if external {
            let addr = std::env::var("REASSAY_UI_ADDR")
                .unwrap_or_else(|_| "127.0.0.1:8787".into());
            wait_ready(&addr, Duration::from_secs(2))?;
            return Ok(format!("http://{addr}"));
        }

        let port = free_port()?;
        let addr = format!("127.0.0.1:{port}");
        let bin = resolve_model_bin()?;
        eprintln!("reassay-desktop: spawning {} ui {addr}", bin.display());
        let child = Command::new(&bin)
            .arg("ui")
            .arg(&addr)
            .spawn()
            .map_err(|e| {
                io::Error::new(
                    e.kind(),
                    format!(
                        "spawn {}: {e} (set REASSAY_MODEL_BIN or place reassay-model beside the shell)",
                        bin.display()
                    ),
                )
            })?;
        #[cfg(windows)]
        bind_job_kill_on_close(&child);
        *CHILD.lock().unwrap() = Some(child);
        wait_ready(&addr, Duration::from_secs(30))?;
        Ok(format!("http://{addr}"))
    }

    /// Windows: put the UI child in a Job with KILL_ON_JOB_CLOSE so force-killing
    /// the shell also tears down `reassay-model`.
    #[cfg(windows)]
    fn bind_job_kill_on_close(child: &Child) {
        use std::os::windows::io::AsRawHandle;
        #[repr(C)]
        struct JobObjectExtendedLimitInformation {
            basic_limit_information: JobObjectBasicLimitInformation,
            io_info: [u64; 6],
            process_memory_limit: usize,
            job_memory_limit: usize,
            peak_process_memory_used: usize,
            peak_job_memory_used: usize,
        }
        #[repr(C)]
        struct JobObjectBasicLimitInformation {
            per_process_user_time_limit: i64,
            per_job_user_time_limit: i64,
            limit_flags: u32,
            minimum_working_set_size: usize,
            maximum_working_set_size: usize,
            active_process_limit: u32,
            affinity: usize,
            priority_class: u32,
            scheduling_class: u32,
        }
        const JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE: u32 = 0x0000_2000;
        const JOB_OBJECT_EXTENDED_LIMIT_INFORMATION_CLASS: u32 = 9;

        #[link(name = "kernel32")]
        unsafe extern "system" {
            fn CreateJobObjectW(attrs: *mut core::ffi::c_void, name: *const u16) -> isize;
            fn SetInformationJobObject(
                job: isize,
                class: u32,
                info: *mut core::ffi::c_void,
                len: u32,
            ) -> i32;
            fn AssignProcessToJobObject(job: isize, process: isize) -> i32;
        }

        unsafe {
            let job = CreateJobObjectW(core::ptr::null_mut(), core::ptr::null());
            if job == 0 || job == -1 {
                return;
            }
            let mut info = JobObjectExtendedLimitInformation {
                basic_limit_information: JobObjectBasicLimitInformation {
                    per_process_user_time_limit: 0,
                    per_job_user_time_limit: 0,
                    limit_flags: JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE,
                    minimum_working_set_size: 0,
                    maximum_working_set_size: 0,
                    active_process_limit: 0,
                    affinity: 0,
                    priority_class: 0,
                    scheduling_class: 0,
                },
                io_info: [0; 6],
                process_memory_limit: 0,
                job_memory_limit: 0,
                peak_process_memory_used: 0,
                peak_job_memory_used: 0,
            };
            let ok = SetInformationJobObject(
                job,
                JOB_OBJECT_EXTENDED_LIMIT_INFORMATION_CLASS,
                &mut info as *mut _ as *mut core::ffi::c_void,
                std::mem::size_of_val(&info) as u32,
            );
            if ok == 0 {
                return;
            }
            let handle = child.as_raw_handle() as isize;
            let _ = AssignProcessToJobObject(job, handle);
            *JOB.lock().unwrap() = Some(job);
        }
    }

    fn resolve_model_bin() -> io::Result<PathBuf> {
        if let Ok(p) = std::env::var("REASSAY_MODEL_BIN") {
            let path = PathBuf::from(p);
            if path.is_file() {
                return Ok(path);
            }
            return Err(io::Error::new(
                ErrorKind::NotFound,
                format!("REASSAY_MODEL_BIN not a file: {}", path.display()),
            ));
        }
        let mut candidates = Vec::new();
        if let Ok(exe) = std::env::current_exe() {
            if let Some(dir) = exe.parent() {
                candidates.push(dir.join("reassay-model.exe"));
                candidates.push(dir.join("reassay-model"));
                candidates.push(dir.join("reassay-model-x86_64-pc-windows-msvc.exe"));
            }
        }
        if let Ok(path) = std::env::var("PATH") {
            for entry in std::env::split_paths(&path) {
                candidates.push(entry.join("reassay-model.exe"));
                candidates.push(entry.join("reassay-model"));
            }
        }
        for c in candidates {
            if c.is_file() {
                return Ok(c);
            }
        }
        Err(io::Error::new(
            ErrorKind::NotFound,
            "reassay-model binary not found; build it and set REASSAY_MODEL_BIN, or use REASSAY_UI_EXTERNAL=1",
        ))
    }

    fn free_port() -> io::Result<u16> {
        let listener = TcpListener::bind("127.0.0.1:0")?;
        Ok(listener.local_addr()?.port())
    }

    fn wait_ready(addr: &str, timeout: Duration) -> io::Result<()> {
        let start = Instant::now();
        loop {
            match TcpStream::connect(addr) {
                Ok(_) => return Ok(()),
                Err(e) => {
                    if start.elapsed() > timeout {
                        return Err(io::Error::new(
                            ErrorKind::TimedOut,
                            format!("UI not ready at {addr}: {e}"),
                        ));
                    }
                    thread::sleep(Duration::from_millis(100));
                }
            }
        }
    }

    fn stop_child() {
        if let Ok(mut guard) = CHILD.lock() {
            if let Some(mut child) = guard.take() {
                let _ = child.kill();
                let _ = child.wait();
            }
        }
    }
}

#[cfg(feature = "tauri-shell")]
fn main() {
    shell::run();
}

#[cfg(not(feature = "tauri-shell"))]
fn main() {
    eprintln!(
        "reassay-desktop scaffold (ADR-0035).\n\
         Dev (D: TEMP recommended if C: is full):\n\
           powershell -File ./scripts/desktop-dev.ps1\n\
         External UI:\n\
           $env:REASSAY_UI_EXTERNAL=1; powershell -File ./scripts/desktop-dev.ps1\n\
         Bundle NSIS:\n\
           powershell -File ./scripts/desktop-bundle.ps1\n\
         See ../README.md"
    );
}
