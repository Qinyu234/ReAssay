//! Witness for R29: a colour change is a fade, never a flash.
//!
//! Why this is a test and not just prose in a design doc: flashing triggers a
//! physiological response, so "gentle" must not be the first thing a future
//! aesthetic pass throws away. Three things are pinned here:
//!
//! 1. nothing in the interface animates by itself (no `@keyframes`, no
//!    `animation:` — that is where flashing comes from);
//! 2. every transition lasts at least 120ms (below 3 changes per second, with
//!    margin);
//! 3. the colour properties (`background-color` / `border-color` / `color`) are
//!    actually in the fade list, so a state switch fades instead of cutting.
//!
//! The `prefers-reduced-motion: reduce` branch is checked too: inside it,
//! movement is dropped while the fade stays — reduced motion must not degrade
//! into a hard cut.

use std::fs;

const MIN_FADE_MS: u32 = 120;

fn css() -> String {
    let raw = fs::read_to_string(concat!(
        env!("CARGO_MANIFEST_DIR"),
        "/desktop/src/styles.css"
    ))
    .expect("desktop/src/styles.css must exist: the stylesheet is where R29 lands");
    strip_comments(&raw)
}

/// Comments are not declarations. Scanning them would make the rule
/// self-defeating: the moment a comment explains "no `animation:` here", the
/// scanner reads it as an animation.
fn strip_comments(css: &str) -> String {
    let mut out = String::with_capacity(css.len());
    let mut rest = css;
    while let Some(open) = rest.find("/*") {
        out.push_str(&rest[..open]);
        match rest[open + 2..].find("*/") {
            Some(close) => rest = &rest[open + 2 + close + 2..],
            None => return out,
        }
    }
    out.push_str(rest);
    out
}

/// Collect every `NNNms` number. Hand-scanned because the kernel has no
/// dependencies (P14), so no regex crate is available.
fn durations_ms(css: &str) -> Vec<u32> {
    let bytes = css.as_bytes();
    let mut out = Vec::new();
    let mut i = 0;
    while i + 1 < bytes.len() {
        if bytes[i] == b'm' && bytes[i + 1] == b's' {
            let mut start = i;
            while start > 0 && bytes[start - 1].is_ascii_digit() {
                start -= 1;
            }
            if start < i {
                let text = std::str::from_utf8(&bytes[start..i]).expect("ascii digits");
                out.push(text.parse::<u32>().expect("digits parse"));
            }
        }
        i += 1;
    }
    out
}

fn reduce_block(css: &str) -> &str {
    let marker = "prefers-reduced-motion: reduce";
    let start = css
        .find(marker)
        .expect("a reduced-motion branch must exist");
    let rest = &css[start..];
    let end = rest
        .find("\n}")
        .expect("the reduced-motion branch must close");
    &rest[..end]
}

/// Positive ①: nothing animates by itself. The harshest flashing in a snapshot
/// almost always comes from `@keyframes`.
#[test]
fn green_nothing_animates_itself() {
    let css = css();
    assert!(
        !css.contains("@keyframes"),
        "styles.css declares @keyframes: that is the entry point for self-animation, which R29 forbids"
    );
    assert!(
        !css.contains("animation:"),
        "styles.css declares animation: any automatic loop can flash"
    );
}

/// Positive ②: every transition is slow enough (>= 120ms); nothing sits on the
/// 3-per-second boundary.
#[test]
fn green_every_fade_is_at_least_120ms() {
    let css = css();
    let found = durations_ms(&css);
    assert!(!found.is_empty(), "styles.css has no transition at all");
    for ms in &found {
        assert!(
            *ms >= MIN_FADE_MS,
            "found a {ms}ms transition: below {MIN_FADE_MS}ms a change is already close to a flash"
        );
    }
}

/// Positive ③: all three colour properties are in the fade list — a colour
/// change fades instead of cutting.
#[test]
fn green_colour_properties_are_faded() {
    let css = css();
    for property in ["background-color", "border-color", "color"] {
        assert!(
            css.contains(&format!("{property} 140ms")),
            "styles.css does not fade {property}: the colour switch becomes a hard cut"
        );
    }
}

/// Positive ④: when the platform asks for reduced motion, movement is removed
/// and the fade is kept.
#[test]
fn green_reduced_motion_drops_movement_keeps_fade() {
    let css = css();
    let block = reduce_block(&css);
    assert!(
        !block.contains("transform"),
        "the reduce branch still transitions transform: movement should disappear, not merely slow down"
    );
    assert!(
        block.contains("background-color"),
        "the reduce branch drops the fade too, which turns a colour switch back into a hard cut"
    );
}
