//! ReAssay desktop shell — thin window over local UI (ADR-0035).
//! Default: stub. Enable `--features tauri-shell` after Tauri 2 prereqs.

#![cfg_attr(all(not(debug_assertions), feature = "tauri-shell"), windows_subsystem = "windows")]

#[cfg(feature = "tauri-shell")]
fn main() {
    tauri::Builder::default()
        .run(tauri::generate_context!())
        .expect("error while running reassay-desktop");
}

#[cfg(not(feature = "tauri-shell"))]
fn main() {
    eprintln!(
        "reassay-desktop scaffold (ADR-0035).\n\
         1) cargo run -p reassay-model -- ui\n\
         2) install Tauri 2 prereqs, then:\n\
            cargo run --features tauri-shell\n\
         See ../README.md"
    );
}
