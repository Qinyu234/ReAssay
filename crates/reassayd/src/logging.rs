use std::io::Write;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum Level {
    Info,
    Error,
}

impl Level {
    fn label(self) -> &'static str {
        match self {
            Level::Info => "INFO",
            Level::Error => "ERROR",
        }
    }
}

pub(crate) fn line(level: Level, message: &str) -> String {
    format!("{} {message}", level.label())
}

pub(crate) fn emit(level: Level, message: &str) {
    let mut stderr = std::io::stderr().lock();
    let _ = writeln!(stderr, "{}", line(level, message));
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn lines_are_level_prefixed_and_stable() {
        assert_eq!(line(Level::Info, "listening"), "INFO listening");
        assert_eq!(line(Level::Error, "failed"), "ERROR failed");
        assert_eq!(line(Level::Info, "same"), line(Level::Info, "same"));
    }
}
