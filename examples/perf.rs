//! 指令性能基线。不是基准框架，就是一把能反复用的尺子——数字只看趋势。
//!
//!   cargo run --release --example perf            # 200 轮 × 5 条指令
//!   cargo run --release --example perf -- 2000    # 量级变化
//!
//! 量的是四件事：解析+执行、整链自检（replay）、逐步撤销、工作区快照。
//! 任何一个变成 O(n²)，这里都会直接看出来。

use reassay::engine::Engine;
use reassay::mcp::{open_caps_from_list, run_script};
use std::path::PathBuf;
use std::sync::atomic::{AtomicU64, Ordering};
use std::time::{Instant, SystemTime, UNIX_EPOCH};

static NEXT: AtomicU64 = AtomicU64::new(0);

fn main() -> std::io::Result<()> {
    let rounds: usize = std::env::args()
        .nth(1)
        .and_then(|value| value.parse().ok())
        .unwrap_or(200);
    let nanos = SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .map(|d| d.as_nanos())
        .unwrap_or(0);
    let dir = std::env::temp_dir().join(format!(
        "reassay-perf-{}-{nanos}-{}",
        std::process::id(),
        NEXT.fetch_add(1, Ordering::Relaxed)
    ));
    std::fs::create_dir_all(&dir)?;
    let mut engine = Engine::open(&dir)?;
    let caps = open_caps_from_list(&["fs"])?;

    let mut script = String::new();
    for round in 0..rounds {
        script.push_str(&format!("mkdir d{round}\n"));
        script.push_str(&format!("echo \"line {round}\" > d{round}/a.txt\n"));
        script.push_str(&format!("echo \"- item {round}\" >> d{round}/a.txt\n"));
        script.push_str(&format!("cp d{round}/a.txt d{round}/b.txt\n"));
        script.push_str(&format!("sed -i s/line/release/ d{round}/a.txt\n"));
        script.push_str(&format!("rm d{round}/b.txt\n"));
    }

    let started = Instant::now();
    let report = run_script(&mut engine, &caps, &script)?;
    let run = started.elapsed();
    assert!(report.ok, "perf script failed: {:?}", report.log);
    let records = engine.records()?;
    let mut kinds: std::collections::BTreeMap<&str, usize> = std::collections::BTreeMap::new();
    for record in &records {
        *kinds.entry(record.kind.as_str()).or_default() += 1;
    }
    println!("records  {} {kinds:?}", records.len());
    let instructions = records
        .iter()
        .filter(|record| record.kind == "instruction")
        .count();
    println!(
        "run      {instructions} instructions in {run:?} ({:.0} µs/instruction)",
        run.as_secs_f64() * 1e6 / instructions as f64
    );

    let started = Instant::now();
    let state = engine.verify()?;
    let verify = started.elapsed();
    assert!(state.matched, "replay must match the live world");
    println!("verify   {instructions} instructions in {verify:?}");

    let seqs: Vec<u64> = engine
        .records()?
        .iter()
        .filter(|record| record.kind == "instruction")
        .map(|record| record.seq)
        .rev()
        .take(rounds.min(200))
        .collect();
    let started = Instant::now();
    for seq in &seqs {
        if let Err(error) = engine.undo(*seq) {
            let payload = records
                .iter()
                .find(|record| record.seq == *seq)
                .map(|record| record.payload.clone())
                .unwrap_or_default();
            let mut leftovers = Vec::new();
            for entry in std::fs::read_dir(&dir)? {
                let entry = entry?;
                if entry.file_type()?.is_dir() {
                    for inner in std::fs::read_dir(entry.path())? {
                        let inner = inner?;
                        leftovers.push(inner.path().display().to_string());
                    }
                }
            }
            panic!(
                "undo {seq} failed: {error}\n  instruction: {payload}\n  leftovers: {leftovers:?}"
            );
        }
    }
    let undo = started.elapsed();
    println!(
        "undo     {} steps in {undo:?} ({:.0} µs/step)",
        seqs.len(),
        undo.as_secs_f64() * 1e6 / seqs.len() as f64
    );

    let started = Instant::now();
    let world = engine.workspace().snapshot()?;
    println!("snapshot {} files in {:?}", world.len(), started.elapsed());

    drop(cleanup(&dir));
    Ok(())
}

fn cleanup(dir: &PathBuf) -> std::io::Result<()> {
    let _ = std::fs::remove_dir_all(dir);
    if let Ok(state) = reassay::engine::state_root(dir) {
        let _ = std::fs::remove_dir_all(state);
    }
    Ok(())
}
