use reassay_rpc::{serve, AppState};
use reassay_store::Store;
use std::net::SocketAddr;
use std::path::PathBuf;
use std::sync::Arc;

mod logging;

#[derive(Debug)]
struct Options {
    root: PathBuf,
    port: u16,
    token: String,
}

fn parse_options() -> Result<Options, String> {
    parse_options_from(std::env::args().skip(1))
}

fn parse_options_from(args: impl Iterator<Item = String>) -> Result<Options, String> {
    let mut args = args;
    let mut root = None;
    let mut port = 0u16;
    let mut token = std::env::var("REASSAY_TOKEN").unwrap_or_default();
    while let Some(flag) = args.next() {
        match flag.as_str() {
            "--root" => root = Some(PathBuf::from(next(&mut args, &flag)?)),
            "--port" => {
                port = next(&mut args, &flag)?
                    .parse()
                    .map_err(|_| "The --port value is not a number. Use a port from 1 to 65535.")?;
            }
            "--token" => token = next(&mut args, &flag)?,
            "--help" | "-h" => {
                return Err("usage: reassayd [--root DIR] [--port N] [--token TOKEN]".to_string())
            }
            other => {
                return Err(format!(
                    "Unknown argument \"{other}\". Check the spelling; see --help."
                ))
            }
        }
    }
    if token.is_empty() {
        return Err(
            "Access token is required: pass --token TOKEN or set REASSAY_TOKEN.".to_string(),
        );
    }
    let root = match root {
        Some(root) => root,
        None => std::env::current_dir().map_err(|error| error.to_string())?,
    };
    Ok(Options { root, port, token })
}

fn next(args: &mut impl Iterator<Item = String>, flag: &str) -> Result<String, String> {
    args.next()
        .ok_or_else(|| format!("\"{flag}\" needs a value after it."))
}

#[tokio::main]
async fn main() -> std::io::Result<()> {
    let options = match parse_options() {
        Ok(options) => options,
        Err(message) => {
            logging::emit(logging::Level::Error, &message);
            std::process::exit(2);
        }
    };

    let store = match Store::open(&options.root.join(".reassay").join("meta.db")) {
        Ok(store) => store,
        Err(error) => {
            logging::emit(
                logging::Level::Error,
                &format!("Could not open the metadata store: {error}"),
            );
            std::process::exit(1);
        }
    };

    let listener =
        tokio::net::TcpListener::bind(SocketAddr::from(([127, 0, 0, 1], options.port))).await?;
    logging::emit(
        logging::Level::Info,
        &format!("reassayd listening on http://{}", listener.local_addr()?),
    );
    serve(listener, Arc::new(AppState::new(store, options.token))).await
}

#[cfg(test)]
mod tests {
    use super::*;

    fn args(list: &[&str]) -> std::vec::IntoIter<String> {
        list.iter()
            .copied()
            .map(String::from)
            .collect::<Vec<_>>()
            .into_iter()
    }

    #[test]
    fn accepts_root_port_and_token() {
        let options = parse_options_from(args(&[
            "--root",
            "/tmp/reassay-ws",
            "--port",
            "9999",
            "--token",
            "t",
        ]))
        .unwrap();
        assert_eq!(options.port, 9999);
        assert_eq!(options.token, "t");
    }

    #[test]
    fn port_must_be_numeric() {
        let error = parse_options_from(args(&["--port", "nope", "--token", "t"])).unwrap_err();
        assert_eq!(
            error,
            "The --port value is not a number. Use a port from 1 to 65535."
        );
    }

    #[test]
    fn unknown_argument_is_rejected() {
        let error = parse_options_from(args(&["--nope", "--token", "t"])).unwrap_err();
        assert_eq!(
            error,
            "Unknown argument \"--nope\". Check the spelling; see --help."
        );
    }

    #[test]
    fn missing_value_is_rejected() {
        let error = parse_options_from(args(&["--root"])).unwrap_err();
        assert_eq!(error, "\"--root\" needs a value after it.");
    }

    #[test]
    fn token_is_required() {
        let error = parse_options_from(args(&["--port", "0"])).unwrap_err();
        assert_eq!(
            error,
            "Access token is required: pass --token TOKEN or set REASSAY_TOKEN."
        );
    }

    #[test]
    fn help_exits_as_an_error() {
        let error = parse_options_from(args(&["--help"])).unwrap_err();
        assert_eq!(
            error,
            "usage: reassayd [--root DIR] [--port N] [--token TOKEN]"
        );
    }
}
