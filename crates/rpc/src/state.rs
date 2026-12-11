use reassay_authority::{Authority, AuthorityError};
use reassay_context::{Context, ContextError};
use reassay_fsatoms::FsError;
use reassay_hlc::{wall_ms, Hlc};
use reassay_path::{PathError, RelPath};
use reassay_provider::{Message, OllamaClient, ProviderError};
use reassay_store::{MountRow, Store, StoreError, TraceRow};
use reassay_workspace::{MountSpec, Overlay, WorkspaceError};
use std::collections::HashMap;
use std::path::PathBuf;
use std::sync::Mutex;

/// One live conversation: an append-only message list bound to one model.
#[derive(Debug, Clone)]
pub struct Session {
    pub id: String,
    pub model: String,
    pub archived: bool,
    pub messages: Vec<Message>,
}

/// Process state shared by every connection.
pub struct AppState {
    pub store: Mutex<Store>,
    pub overlays: Mutex<HashMap<String, Overlay>>,
    pub sessions: Mutex<HashMap<String, Session>>,
    pub contexts: Mutex<HashMap<String, Context>>,
    pub authority: Mutex<Authority>,
    pub clock: Mutex<Hlc>,
    pub now_ms: Box<dyn Fn() -> u64 + Send + Sync>,
    pub token: String,
    pub seq: Mutex<u64>,
    pub id_seq: Mutex<u64>,
    pub provider: OllamaClient,
}

impl std::fmt::Debug for AppState {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        f.debug_struct("AppState")
            .field("token", &"<redacted>")
            .finish_non_exhaustive()
    }
}

/// A typed instruction failure.
#[derive(Debug, Clone)]
pub struct RpcError {
    pub code: &'static str,
    pub detail: String,
}

impl RpcError {
    pub fn new(code: &'static str, detail: impl Into<String>) -> RpcError {
        RpcError {
            code,
            detail: detail.into(),
        }
    }
}

impl From<FsError> for RpcError {
    fn from(error: FsError) -> Self {
        RpcError::new(error.code(), error.to_string())
    }
}

impl From<AuthorityError> for RpcError {
    fn from(error: AuthorityError) -> Self {
        RpcError::new(error.code(), error.to_string())
    }
}

impl From<StoreError> for RpcError {
    fn from(error: StoreError) -> Self {
        RpcError::new(error.code(), error.to_string())
    }
}

impl From<PathError> for RpcError {
    fn from(error: PathError) -> Self {
        RpcError::new(error.code(), error.to_string())
    }
}

impl From<WorkspaceError> for RpcError {
    fn from(error: WorkspaceError) -> Self {
        RpcError::new(error.code(), error.to_string())
    }
}

impl From<ProviderError> for RpcError {
    fn from(error: ProviderError) -> Self {
        RpcError::new(error.code(), error.to_string())
    }
}

impl From<ContextError> for RpcError {
    fn from(error: ContextError) -> Self {
        RpcError::new(error.code(), error.to_string())
    }
}

impl AppState {
    pub fn new(store: Store, token: String) -> AppState {
        Self::new_with_clock(store, token, wall_ms)
    }

    #[expect(
        clippy::expect_used,
        reason = "invariant: DEFAULT_BASE_URL and DEFAULT_MODEL are valid provider settings"
    )]
    pub fn new_with_clock(
        store: Store,
        token: String,
        now_ms: impl Fn() -> u64 + Send + Sync + 'static,
    ) -> AppState {
        let provider = OllamaClient::new(
            reassay_provider::DEFAULT_BASE_URL,
            reassay_provider::DEFAULT_MODEL,
        )
        .expect("provider");
        let overlays = load_overlays(&store);
        let sessions = load_sessions(&store);
        let contexts = load_contexts(&store);
        let seq = seed_seq(&sessions, &contexts);
        let now = now_ms();
        let mut clock = Hlc::starting_at(now);
        if let Some(latest) = store.latest_hlc().ok().flatten() {
            clock = clock.observe(latest, now);
        }
        AppState {
            store: Mutex::new(store),
            overlays: Mutex::new(overlays),
            sessions: Mutex::new(sessions),
            contexts: Mutex::new(contexts),
            authority: Mutex::new(Authority::new()),
            clock: Mutex::new(clock),
            now_ms: Box::new(now_ms),
            token,
            seq: Mutex::new(0),
            id_seq: Mutex::new(seq),
            provider,
        }
    }

    pub fn with_provider(mut self, provider: OllamaClient) -> AppState {
        self.provider = provider;
        self
    }

    #[expect(clippy::expect_used, reason = "invariant: clock lock")]
    pub(crate) fn next_hlc(&self) -> Hlc {
        let mut clock = self.clock.lock().expect("clock lock");
        clock.tick((self.now_ms)())
    }

    #[expect(clippy::expect_used, reason = "invariant: seq lock")]
    fn next_trace_id(&self, hlc: Hlc) -> [u8; 16] {
        let mut seq = self.seq.lock().expect("seq lock");
        *seq = seq.saturating_add(1);
        let mut id = [0u8; 16];
        id[..8].copy_from_slice(&hlc.wall_ms.to_be_bytes());
        id[8..12].copy_from_slice(&hlc.counter.to_be_bytes());
        id[12..].copy_from_slice(&(*seq as u32).to_be_bytes());
        id
    }

    pub(crate) fn record(&self, instruction: &str, principal: &str, error: Option<&RpcError>) {
        let hlc = self.next_hlc();
        let row = TraceRow {
            trace_id: self.next_trace_id(hlc),
            hlc,
            instruction: instruction.to_string(),
            principal: principal.to_string(),
            input_snapshot: None,
            output_snapshot: None,
            status: if error.is_some() {
                "rejected".to_string()
            } else {
                "ok".to_string()
            },
            error_code: error.map(|error| error.code.to_string()),
        };
        if let Ok(store) = self.store.lock() {
            let _ = store.append_trace(&row);
        }
    }

    #[expect(clippy::expect_used, reason = "invariant: sessions lock")]
    pub(crate) fn session(&self, id: &str) -> Result<Session, RpcError> {
        self.sessions
            .lock()
            .expect("sessions lock")
            .get(id)
            .cloned()
            .ok_or_else(|| {
                RpcError::new(
                    "not_found",
                    format!("No conversation \"{id}\" exists. Create one first, or check the id."),
                )
            })
    }

    #[expect(clippy::expect_used, reason = "invariant: contexts lock")]
    pub(crate) fn context(&self, id: &str) -> Result<Context, RpcError> {
        self.contexts
            .lock()
            .expect("contexts lock")
            .get(id)
            .cloned()
            .ok_or_else(|| {
                RpcError::new(
                    "not_found",
                    format!("No context \"{id}\" exists. Create it first, or check the id."),
                )
            })
    }

    #[expect(clippy::expect_used, reason = "invariant: overlays lock")]
    pub(crate) fn overlay_for(&self, name: &str) -> Result<Overlay, RpcError> {
        let overlays = self.overlays.lock().expect("overlays lock");
        overlays.get(name).cloned().ok_or_else(|| {
            RpcError::new(
                "not_found",
                format!("No workspace \"{name}\" exists. Create it first, or check the name."),
            )
        })
    }

    pub(crate) fn mount_specs(&self, name: &str) -> Result<Vec<MountSpec>, RpcError> {
        let overlay = self.overlay_for(name)?;
        Ok(overlay.mounts().to_vec())
    }

    /// Rebuild one workspace's overlay from persisted mounts, dropping any
    /// in-memory-only mount state. Returns the restored mounts.
    #[expect(clippy::expect_used, reason = "invariant: store lock; overlays lock")]
    pub(crate) fn reload_mounts(&self, name: &str) -> Result<Vec<MountSpec>, RpcError> {
        let store = self.store.lock().expect("store lock");
        let id = store.workspace_id_by_name(name)?.ok_or_else(|| {
            RpcError::new(
                "not_found",
                format!("No workspace \"{name}\" exists. Create it first, or check the name."),
            )
        })?;
        let rows = store.list_mounts(&id)?;
        let mounts: Vec<MountSpec> = rows.iter().map(mount_spec).collect();
        let mut overlays = self.overlays.lock().expect("overlays lock");
        overlays.insert(name.to_string(), Overlay::new(mounts.clone()));
        Ok(mounts)
    }
}

fn mount_spec(row: &MountRow) -> MountSpec {
    MountSpec {
        mount_path: RelPath::parse(&row.mount_path).unwrap_or(RelPath::root()),
        source: PathBuf::from(&row.source_root),
        snapshot: row.snapshot_id,
    }
}

/// Rebuild every persisted workspace overlay at startup.
fn load_overlays(store: &Store) -> HashMap<String, Overlay> {
    let mut map = HashMap::new();
    let workspaces = store.list_workspaces().unwrap_or_default();
    for (id, _name) in workspaces {
        let rows = store.list_mounts(&id).unwrap_or_default();
        let overlay = Overlay::new(rows.iter().map(mount_spec).collect());
        map.insert(id, overlay);
    }
    map
}

/// Rebuild persisted sessions and their messages at startup.
fn load_sessions(store: &Store) -> HashMap<String, Session> {
    let mut map = HashMap::new();
    for row in store.list_sessions().unwrap_or_default() {
        let messages = store
            .read_session_messages(&row.id)
            .unwrap_or_default()
            .into_iter()
            .map(|message| message_from(&message.role, &message.payload))
            .collect();
        map.insert(
            row.id.clone(),
            Session {
                id: row.id,
                model: row.model,
                archived: row.archived,
                messages,
            },
        );
    }
    map
}

/// Rebuild persisted contexts and their events at startup.
fn load_contexts(store: &Store) -> HashMap<String, Context> {
    let mut map = HashMap::new();
    for row in store.list_contexts().unwrap_or_default() {
        let mut context = Context::create(&row.id, &row.model_spec);
        for event in store.read_context_events(&row.id).unwrap_or_default() {
            let _ = context.append(event.seq, &event.kind, &event.payload);
        }
        if row.archived {
            context.archive();
        }
        map.insert(row.id, context);
    }
    map
}

fn message_from(role: &str, payload: &str) -> Message {
    match role {
        "assistant" => Message::assistant(payload),
        "system" => Message::system(payload),
        _ => Message::user(payload),
    }
}

/// Seed the id counter from persisted session/context ids so a restart never
/// reuses a primary key.
fn seed_seq(sessions: &HashMap<String, Session>, contexts: &HashMap<String, Context>) -> u64 {
    let mut max = 0u64;
    for id in sessions.keys().chain(contexts.keys()) {
        let digits = id
            .chars()
            .skip_while(|ch| !ch.is_ascii_digit())
            .take_while(char::is_ascii_digit)
            .collect::<String>();
        if let Ok(n) = digits.parse::<u64>() {
            max = max.max(n);
        }
    }
    max
}
