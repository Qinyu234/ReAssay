//! 指令性能尺子。只看趋势，不做绝对断言。
//!
//!   cargo run --release --example perf            # 200 轮 × 6 条指令，跑 3 遍取中位
//!   cargo run --release --example perf -- 500 5   # 轮数、遍数
//!
//! 量四件事：解析+执行、整链自检（replay）、逐步撤销、工作区快照。任何一个
//! 变成 O(n²)，这里会直接看出来。这台机器上单条指令的下限由 OS 决定：
//! 每条记录一次 `fsync`（~0.5 ms）+ 每次建/改名文件被杀毒软件扫一遍（~0.4 ms）。

use reassay::engine::Engine;
use reassay::mcp::{open_caps_from_list, run_script};
use std::path::PathBuf;
use std::sync::atomic::{AtomicU64, Ordering};
use std::time::{Instant, SystemTime, UNIX_EPOCH};

static NEXT: AtomicU64 = AtomicU64::new(0);

struct Stats(Vec<f64>);

impl Stats {
    fn push(&mut self, seconds: f64) {
        self.0.push(seconds);
    }

    fn show(&self, label: &str, unit: &str) -> String {
        let mut sorted = self.0.clone();
        sorted.sort_by(|a, b| a.partial_cmp(b).unwrap());
        let median = sorted[sorted.len() / 2];
        format!(
            "{label:<22} {:>8.2} {unit}   [{:.2} .. {:.2}]",
            median,
            sorted[0],
            sorted[sorted.len() - 1]
        )
    }
}

fn main() -> std::io::Result<()> {
    let rounds: usize = std::env::args()
        .nth(1)
        .and_then(|value| value.parse().ok())
        .unwrap_or(200);
    let repeats: usize = std::env::args()
        .nth(2)
        .and_then(|value| value.parse().ok())
        .unwrap_or(3);

    let mut script = String::new();
    for round in 0..rounds {
        script.push_str(&format!("mkdir d{round}\n"));
        script.push_str(&format!("echo \"line {round}\" > d{round}/a.txt\n"));
        script.push_str(&format!("echo \"- item {round}\" >> d{round}/a.txt\n"));
        script.push_str(&format!("cp d{round}/a.txt d{round}/b.txt\n"));
        script.push_str(&format!("sed -i s/line/release/ d{round}/a.txt\n"));
        script.push_str(&format!("rm d{round}/b.txt\n"));
    }

    let caps = open_caps_from_list(&["fs"])?;
    let (mut run, mut verify, mut undo, mut snapshot) = (
        Stats(Vec::new()),
        Stats(Vec::new()),
        Stats(Vec::new()),
        Stats(Vec::new()),
    );
    let mut instructions = 0;
    for _ in 0..repeats {
        let dir = temp_dir();
        let mut engine = Engine::open_as(&dir, reassay::user::UserId::local())?;

        let started = Instant::now();
        let report = run_script(&mut engine, &caps, &script)?;
        let elapsed = started.elapsed().as_secs_f64();
        assert!(report.ok, "perf script failed: {:?}", report.log);
        let records = engine.records()?;
        instructions = records.len();
        assert_eq!(instructions, rounds * 6, "one record per instruction");
        run.push(elapsed * 1e6 / instructions as f64);

        let started = Instant::now();
        let state = engine.verify()?;
        verify.push(started.elapsed().as_secs_f64() * 1e6 / instructions as f64);
        assert!(state.matched, "replay must match the live world");

        let seqs: Vec<u64> = records
            .iter()
            .filter(|record| record.kind == "instruction")
            .map(|record| record.seq)
            .rev()
            .take(rounds.min(200))
            .collect();
        let started = Instant::now();
        for seq in &seqs {
            engine.undo(*seq)?;
        }
        undo.push(started.elapsed().as_secs_f64() * 1e6 / seqs.len() as f64);

        let started = Instant::now();
        let world = engine.workspace().snapshot()?;
        snapshot.push(started.elapsed().as_secs_f64() * 1e3);
        assert!(!world.is_empty());
        cleanup(&dir);
    }

    println!("{instructions} instructions × {repeats} runs");
    println!("{}", run.show("run (per instruction)", "µs"));
    println!("{}", verify.show("verify (per instr)", "µs"));
    println!("{}", undo.show("undo (per step)", "µs"));
    println!("{}", snapshot.show("snapshot (per call)", "ms"));
    Ok(())
}

fn temp_dir() -> PathBuf {
    let nanos = SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .map(|d| d.as_nanos())
        .unwrap_or(0);
    let dir = std::env::temp_dir().join(format!(
        "reassay-perf-{}-{nanos}-{}",
        std::process::id(),
        NEXT.fetch_add(1, Ordering::Relaxed)
    ));
    let _ = std::fs::remove_dir_all(&dir);
    dir
}

fn cleanup(dir: &PathBuf) {
    let _ = std::fs::remove_dir_all(dir);
    if let Ok(state) = reassay::engine::state_root(dir) {
        let _ = std::fs::remove_dir_all(state);
    }
}
