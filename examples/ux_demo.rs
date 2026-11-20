//! 造一个可截图的演示项目：root 账号 → 项目 → 文件与引用 → 规格与来源判定。
//!
//! `cargo run --quiet --example ux_demo -- target\ux-demo`
//!
//! 只用公开 API，不绕过任何门：账号由 kernel 发号，项目走受保护写，
//! 规格与来源判定都走 `spec` 的门。它的用途是让桌面端第一次打开就有东西看。

use reassay::capability::Caps;
use reassay::engine::Engine;
use reassay::instruction::StoredEvent;
use reassay::spec::{self, Source};
use reassay::user::UserId;
use reassay::{brief, project, users};

fn write(engine: &mut Engine, path: &str, body: &str) -> std::io::Result<u64> {
    engine.execute(StoredEvent::redirect(path, body.as_bytes().to_vec()))
}

fn main() -> std::io::Result<()> {
    let root = std::env::args()
        .nth(1)
        .unwrap_or_else(|| "target/ux-demo".to_string());

    // ① 注册 root：只有 kernel 能发号。
    let mut kernel = Engine::open_as(&root, UserId::kernel())?;
    let account = users::register_root(&mut kernel, "ada")?;
    drop(kernel);

    // `UX_STOP=account`：只注册到这一步，用来截「还没有项目」那一屏。
    if std::env::var("UX_STOP").as_deref() == Ok("account") {
        println!("account={} id={}", account.name, account.id);
        return Ok(());
    }

    // ② 以这个人的身份建项目。
    let owner = UserId::new(account.id);
    let mut engine = Engine::open_as(&root, owner)?;
    let project = project::create(&mut engine, &owner, "reassay-demo")?;

    // ③ 写几个互相引用的文件：引用树要有边可看。
    write(
        &mut engine,
        "notes.md",
        "# Notes\n\n见 docs/design.md 与 src/app.py。\n",
    )?;
    write(
        &mut engine,
        "docs/design.md",
        "# Design\n\n[app](../src/app.py)\n[notes](../notes.md)\n",
    )?;
    write(
        &mut engine,
        "src/app.py",
        "from src.util import helper\n\n\ndef greet(name: str) -> str:\n    return helper(name)\n",
    )?;
    write(
        &mut engine,
        "src/util.py",
        "def helper(name: str) -> str:\n    return f'hi {name}'\n",
    )?;
    write(
        &mut engine,
        "tests/test_app.py",
        "from src.app import greet\n\n\ndef test_greet():\n    assert greet('x') == 'hi x'\n",
    )?;

    // ④ 设计期三条需求，分别 BUILD／REFER／REUSE。
    let first = spec::add(
        &mut engine,
        &owner,
        "When a greeting is requested, the kernel shall report the name.",
    )?;
    let second = spec::add(
        &mut engine,
        &owner,
        "When a file is written, the kernel shall log a record.",
    )?;
    let third = spec::add(
        &mut engine,
        &owner,
        "While the world grows, the kernel shall keep the chain append-only.",
    )?;
    spec::decide(&mut engine, &owner, &first.id, Source::Build, "own module")?;
    spec::decide(
        &mut engine,
        &owner,
        &second.id,
        Source::Refer,
        "follow F01 shape",
    )?;
    spec::decide(
        &mut engine,
        &owner,
        &third.id,
        Source::Reuse,
        "reuse record",
    )?;

    // ⑤ 落地期：REFER 收敛成 BUILD，门才开。
    spec::decide(&mut engine, &owner, &second.id, Source::Build, "converged")?;

    // ⑥ 跑一次预设：执行臂写一个文件，验收臂只看判据与链。
    let report = brief::run(
        &mut engine,
        &Caps::default_open(),
        &owner,
        "echo hello > greeting.txt\n",
    )?;

    println!(
        "project={} owner={} specs=3 verified={} failures={:?} exec={} verify={}",
        project.name,
        project.owner,
        report.verified,
        report.failures,
        report.exec_seq,
        report.verify_seq
    );
    Ok(())
}
